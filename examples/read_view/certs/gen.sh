#!/bin/bash

set -e

BASE_DIR="$(dirname "$0")"
mkdir -p "$BASE_DIR"

# Ключи безопасности TCM (нужны начиная с TCM 1.12.0): ключ подписи конфигураций
# (RSA PKCS#1) и ключ шифрования секретов (AES-256, 32 байта). Флаг -traditional
# нужен, потому что OpenSSL 3.x по умолчанию создаёт ключ в формате PKCS#8.
openssl genrsa -traditional -out "$BASE_DIR/tcm-signature.pem" 2048
openssl rand -out "$BASE_DIR/tcm-encryption.key" 32
chmod 600 "$BASE_DIR/tcm-signature.pem" "$BASE_DIR/tcm-encryption.key"
