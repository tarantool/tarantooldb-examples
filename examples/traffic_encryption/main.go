package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/tarantool/go-storage"
	"github.com/tarantool/go-storage/driver/etcd"
	"github.com/tarantool/go-tlog"
	clientv3 "go.etcd.io/etcd/client/v3"
	"gopkg.in/yaml.v3"
)

var startTime = time.Now()

func main() {
	tlogger, err := tlog.New(tlog.Opts{
		Level:  tlog.LevelInfo,
		Format: tlog.FormatText,
		Path:   "stdout",
	})
	if err != nil {
		log.Fatalf("failed to create logger: %s", err)
	}
	defer tlogger.Close()

	logger := tlogger.Logger()

	// Read environment variables to connect to config storage.
	startCfg := WorkerStartCfg{}
	if err = startCfg.ReadEnv(); err != nil {
		logger.Error("failed read config storage config", "err", err)
		return
	}

	// Connect to etcd to retrieve the worker's configuration.
	client, err := newEtcdClient(startCfg)
	if err != nil {
		logger.Error("unable to start etcd client", "err", err)
		return
	}
	defer client.Close()

	baseStorage := storage.NewStorage(etcd.New(client))

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	workerCfg, err := getWorkerConfig(ctx, baseStorage, startCfg)
	if err != nil {
		logger.Error("failed to get worker's config", "err", err)
		return
	}

	// Default Go metrics registry.
	reg := prometheus.NewRegistry()
	reg.MustRegister(
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
		collectors.NewGoCollector(),
	)

	mux := http.NewServeMux()
	mux.Handle(workerCfg.Instrumentation.MetricsURL, promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))
	mux.HandleFunc(workerCfg.Instrumentation.LivenessURL, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"alive","details":{"memory":"ok"}}`))
	})
	mux.HandleFunc(workerCfg.Instrumentation.InfoURL, func(w http.ResponseWriter, r *http.Request) {
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		info := InfoResponse{
			Version:          "0.0.1",
			UptimeSeconds:    time.Since(startTime).Seconds(),
			MemoryUsageBytes: ms.Alloc,
			ExtraInfo: map[string]string{
				"AppName": "traffic-encryption-worker",
			},
		}
		body, err := json.Marshal(info)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write(body)
	})

	listen := workerCfg.Config.RolesHTTPD.Instrumentation
	addr := listen.Listen

	server := &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	if listen.SSLCertFile != "" {
		tlsConfig, err := listen.tlsConfig()
		if err != nil {
			logger.Error("failed to configure instrumentation TLS", "err", err)
			return
		}
		server.TLSConfig = tlsConfig
		logger.Info("starting instrumentation server", "addr", addr, "tls", true)
		if err = server.ListenAndServeTLS(listen.SSLCertFile, listen.SSLKeyFile); err != nil {
			logger.Error("failed to start instrumentation server", "err", err)
		}
	} else {
		logger.Info("starting instrumentation server", "addr", addr)
		if err = server.ListenAndServe(); err != nil {
			logger.Error("failed to start instrumentation server", "err", err)
		}
	}
}

// newEtcdClient creates an etcd client. If the SSL-related environment
// variables are set, the connection uses TLS with mutual authentication (mTLS).
func newEtcdClient(cfg WorkerStartCfg) (*clientv3.Client, error) {
	clientCfg := clientv3.Config{
		Endpoints: cfg.EtcdEndpoints,
	}

	if cfg.EtcdSSLCAFile != "" {
		caPEM, err := os.ReadFile(cfg.EtcdSSLCAFile)
		if err != nil {
			return nil, fmt.Errorf("read etcd ssl ca file: %w", err)
		}

		caPool := x509.NewCertPool()
		if !caPool.AppendCertsFromPEM(caPEM) {
			return nil, fmt.Errorf("etcd ssl ca file %q has no certificates", cfg.EtcdSSLCAFile)
		}

		tlsCfg := &tls.Config{
			RootCAs:    caPool,
			MinVersion: tls.VersionTLS12,
		}

		if cfg.EtcdSSLCertFile != "" && cfg.EtcdSSLKeyFile != "" {
			cert, err := tls.LoadX509KeyPair(cfg.EtcdSSLCertFile, cfg.EtcdSSLKeyFile)
			if err != nil {
				return nil, fmt.Errorf("load etcd client cert/key: %w", err)
			}
			tlsCfg.Certificates = []tls.Certificate{cert}
		}

		clientCfg.TLS = tlsCfg
	}

	return clientv3.New(clientCfg)
}

func getWorkerConfig(ctx context.Context, configStorage storage.Storage, startCfg WorkerStartCfg) (*WorkerConfig, error) {
	prefix := filepath.Join(startCfg.EtcdPrefix, "instances", startCfg.HostName)
	resp, err := configStorage.Range(ctx, storage.WithPrefix(prefix))
	if err != nil {
		return nil, fmt.Errorf("failed read worker config: %w", err)
	}
	if len(resp) == 0 {
		return nil, fmt.Errorf("get no config for workers in path: %s", prefix)
	}

	var cfg WorkerConfig
	for _, r := range resp {
		if string(r.Key) == filepath.Join(prefix, startCfg.WorkerName) {
			if err = yaml.Unmarshal(r.Value, &cfg); err != nil {
				return nil, fmt.Errorf("failed unmarshal worker config: %w", err)
			}
			return &cfg, nil
		}
	}

	return nil, fmt.Errorf("get no config for workers in path: %s, %s", prefix, startCfg.WorkerName)
}

type WorkerStartCfg struct {
	WorkerName    string
	HostName      string
	EtcdEndpoints []string
	EtcdPrefix    string
	// EtcdSSLCAFile, EtcdSSLCertFile and EtcdSSLKeyFile are optional. When the
	// CA file is set, the worker connects to etcd over TLS; the client
	// certificate and key enable mutual authentication (mTLS).
	EtcdSSLCAFile   string
	EtcdSSLCertFile string
	EtcdSSLKeyFile  string
}

func (c *WorkerStartCfg) ReadEnv() error {
	var ok bool
	c.WorkerName, ok = os.LookupEnv("TDB_WORKER_NAME")
	if !ok {
		return fmt.Errorf("TDB_WORKER_NAME not set")
	}
	endpoints, ok := os.LookupEnv("TDB_WORKER_CONFIG_ETCD_ENDPOINTS")
	if !ok {
		return fmt.Errorf("TDB_WORKER_CONFIG_ETCD_ENDPOINTS not set")
	}
	c.EtcdEndpoints = strings.Split(endpoints, ",")
	c.EtcdPrefix, ok = os.LookupEnv("TDB_WORKER_CONFIG_ETCD_PREFIX")
	if !ok {
		return fmt.Errorf("TDB_WORKER_CONFIG_ETCD_PREFIX not set")
	}
	c.HostName, ok = os.LookupEnv("TDB_WORKER_HOST_NAME")
	if !ok {
		return fmt.Errorf("TDB_WORKER_HOST_NAME not set")
	}

	// Optional SSL settings for the etcd connection.
	c.EtcdSSLCAFile, _ = os.LookupEnv("TDB_WORKER_CONFIG_ETCD_SSL_CA_FILE")
	c.EtcdSSLCertFile, _ = os.LookupEnv("TDB_WORKER_CONFIG_ETCD_SSL_SSL_CERT")
	c.EtcdSSLKeyFile, _ = os.LookupEnv("TDB_WORKER_CONFIG_ETCD_SSL_SSL_KEY")

	return nil
}

type WorkerConfig struct {
	Type            string                `yaml:"type"`
	Instrumentation InstrumentationConfig `yaml:"instrumentation"`
	Config          WorkerRuntimeConfig   `yaml:"config"`
}

type InstrumentationConfig struct {
	URL           string `yaml:"url"`
	MetricsURL    string `yaml:"metrics_url"`
	MetricsFormat string `yaml:"metrics_format"`
	LivenessURL   string `yaml:"liveness_url"`
	InfoURL       string `yaml:"info_url"`
	Binary        string `yaml:"binary"`
}

// ListenSection maps the HTTP server of a role, e.g. config.roles.httpd.instrumentation.
type ListenSection struct {
	Listen        string `yaml:"listen"`
	SSLCertFile   string `yaml:"ssl_cert_file"`
	SSLKeyFile    string `yaml:"ssl_key_file"`
	SSLCACertFile string `yaml:"ssl_ca_file"`
}

type HTTPDConfig struct {
	Instrumentation ListenSection `yaml:"instrumentation"`
}

type WorkerRuntimeConfig struct {
	RolesHTTPD HTTPDConfig `yaml:"roles.httpd"`
}

// tlsConfig builds the TLS configuration for the instrumentation server.
// If ssl_ca_file is set, client certificates are required and verified (mTLS).
func (l ListenSection) tlsConfig() (*tls.Config, error) {
	cert, err := tls.LoadX509KeyPair(l.SSLCertFile, l.SSLKeyFile)
	if err != nil {
		return nil, fmt.Errorf("load cert/key: %w", err)
	}

	config := &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS12,
	}

	if l.SSLCACertFile != "" {
		caPEM, err := os.ReadFile(l.SSLCACertFile)
		if err != nil {
			return nil, fmt.Errorf("read ssl_ca_file: %w", err)
		}

		caPool := x509.NewCertPool()
		if !caPool.AppendCertsFromPEM(caPEM) {
			return nil, fmt.Errorf("ssl_ca_file %q has no certificates", l.SSLCACertFile)
		}

		config.ClientCAs = caPool
		config.ClientAuth = tls.RequireAndVerifyClientCert
	}

	return config, nil
}

type InfoResponse struct {
	Version          string            `json:"version"`
	UptimeSeconds    float64           `json:"uptime_seconds"`
	MemoryUsageBytes uint64            `json:"memory_usage_bytes"`
	ExtraInfo        map[string]string `json:"extra_info,omitempty"`
}
