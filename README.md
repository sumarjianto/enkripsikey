# 🔐 EnkripsiKey KMS / Enterprise Key Management System

**Enterprise Key Management System** powered by [HashiCorp Vault](https://www.vaultproject.io/) Transit Engine.
*Sistem Manajemen Kunci Enkripsi tingkat enterprise berbasis HashiCorp Vault Transit Engine.*

> Backend: **Go (Gin)** | Frontend: **React (Vite + Tailwind)** | KMS: **HashiCorp Vault** | DB: **MySQL 8**

---

## 📦 Architecture / Arsitektur

```text
┌──────────────┐     ┌──────────────┐     ┌──────────────┐
│   React SPA  │────▶│  Go Backend  │────▶│  Vault KMS   │
│   (Caddy:80) │     │  (Gin:8080)  │     │  (:8200)     │
└──────────────┘     └──────┬───────┘     └──────────────┘
                            │
                     ┌──────▼───────┐
                     │   MySQL 8    │
                     │  (:3306)     │
                     └──────────────┘
```

---

## 🇮🇩 Panduan Bahasa Indonesia

### 🚀 Instalasi

**Prasyarat:**
- [Docker](https://www.docker.com/) atau [Podman](https://podman.io/) dengan Compose plugin terinstall.
- Port yang kosong: `80` (Frontend), `8080` (Backend API), `3306` (MySQL), `8200` (Vault).

**1. Clone Repositori**
```bash
git clone <repo-url> enkripsikey
cd enkripsikey
```

**2. Jalankan Mode Production (Rekomendasi)**
Mode ini menggunakan data persisten dan inisialisasi Vault otomatis.
```bash
docker-compose -f docker-compose.prod.yml up -d --build
```
*Catatan: Tunggu beberapa detik agar Vault otomatis diinisialisasi dan di-unseal oleh container `vault-init-prod`.*

**Atau Jalankan Mode Development (Dev)**
Cocok untuk pengembangan lokal (tanpa data persisten di Vault).
```bash
docker-compose -f podman-compose.yml up -d --build
```

**3. Verifikasi Instalasi**
Cek status semua container harus `Up` atau `Running`:
```bash
docker-compose -f docker-compose.prod.yml ps
```

### 💡 Cara Penggunaan

**1. Mengakses Dashboard Web**
- Buka browser dan arahkan ke alamat: **http://localhost**
- Login menggunakan kredensial default administrator:
  - **Email:** `admin@filamentphp.com`
  - **Password:** `password`
- Dari dashboard, Anda bisa melihat statistik operasional, mengelola user, membuat kunci enkripsi, dan melihat log audit kriptografi.

**2. Membuat Kunci Enkripsi (Key)**
- Buka menu **Key Management** di sidebar.
- Klik **New Key** (atau tombol +).
- Masukkan nama kunci (contoh: `my-super-key`) tanpa spasi.
- Kunci Anda sekarang siap digunakan untuk enkripsi.

**3. Menggunakan API (melalui Postman)**
1. Buka aplikasi Postman.
2. Import file koleksi `EnkripsiKey_KMS.postman_collection.json` yang ada di root direktori proyek ini.
3. Jalankan request **Login & Get Token** di dalam folder `0. Authentication`. Token akan otomatis tersimpan.
4. Anda sekarang dapat mencoba endpoint Enkripsi, Dekripsi, Tokenisasi, atau Masking dari folder lainnya.
5. *Contoh Enkripsi:* Kirim POST request ke `/api/encrypt` dengan payload `{"key_name": "my-super-key", "plaintext": "rahasia perusahaan"}`. API akan mengembalikan `ciphertext`.

---

## 🇬🇧 English Guide

### 🚀 Installation

**Prerequisites:**
- [Docker](https://www.docker.com/) or [Podman](https://podman.io/) with the Compose plugin installed.
- Available ports: `80` (Frontend), `8080` (Backend API), `3306` (MySQL), `8200` (Vault).

**1. Clone the Repository**
```bash
git clone <repo-url> enkripsikey
cd enkripsikey
```

**2. Run Production Mode (Recommended)**
This mode sets up persistent data storage and features automated Vault initialization.
```bash
docker-compose -f docker-compose.prod.yml up -d --build
```
*Note: Wait a few seconds for Vault to be automatically initialized and unsealed by the `vault-init-prod` container.*

**Or Run Development Mode (Dev)**
Best for local development (Vault data is strictly in-memory and non-persistent).
```bash
docker-compose -f podman-compose.yml up -d --build
```

**3. Verify Installation**
Ensure all containers show an `Up` or `Running` status:
```bash
docker-compose -f docker-compose.prod.yml ps
```

### 💡 How to Use

**1. Accessing the Web Dashboard**
- Open your browser and navigate to: **http://localhost**
- Log in using the default administrator credentials:
  - **Email:** `admin@filamentphp.com`
  - **Password:** `password`
- From the dashboard, you can view operational statistics, manage users, create encryption keys, and view cryptographic audit logs.

**2. Creating an Encryption Key**
- Navigate to the **Key Management** menu in the sidebar.
- Click **New Key** (or the + button).
- Enter a name for your key (e.g., `my-super-key`) without spaces.
- Your key is now ready for cryptographic operations.

**3. Using the API (via Postman)**
1. Open the Postman application.
2. Import the `EnkripsiKey_KMS.postman_collection.json` file located in the root of this project.
3. Execute the **Login & Get Token** request inside the `0. Authentication` folder. The JWT token will be saved automatically.
4. You can now test endpoints for Encryption, Decryption, Tokenization, or Data Masking from the other folders.
5. *Encryption Example:* Send a POST request to `/api/encrypt` with the payload `{"key_name": "my-super-key", "plaintext": "company secret"}`. The API will respond with the `ciphertext`.

---

## 📡 API Reference Reference / Referensi API

### Public Endpoints (No Token Required)

| Method | URL | Description |
|---|---|---|
| `POST` | `/api/login` | Login, get JWT token |
| `GET` | `/api/health` | Check Vault & Database health status |

### Protected Endpoints (Requires Bearer Token)

#### Encryption Methods
| Method | URL | Description |
|---|---|---|
| `POST` | `/api/encrypt` | Encrypt plaintext |
| `POST` | `/api/decrypt` | Decrypt ciphertext |
| `POST` | `/api/encrypt-batch` | Bulk encrypt an array of plaintexts |
| `POST` | `/api/decrypt-batch` | Bulk decrypt an array of ciphertexts |
| `POST` | `/api/datakey` | Generate data encryption key (envelope encryption) |
| `POST` | `/api/rewrap` | Re-encrypt data using the latest key version |

#### Key Management
| Method | URL | Description |
|---|---|---|
| `GET` | `/api/keys` | List all encryption keys |
| `POST` | `/api/keys/create` | Create a new encryption key |
| `POST` | `/api/keys/rotate` | Rotate an existing encryption key |
| `GET` | `/api/keys/backup/:keyName` | Export/backup key material |

#### Data Anonymization
| Method | URL | Description |
|---|---|---|
| `POST` | `/api/tokenize` | Tokenize sensitive data into a UUID mapping |
| `POST` | `/api/detokenize` | Retrieve original data using the UUID token |
| `POST` | `/api/mask` | On-the-fly logical data masking (email, CC, etc.) |

---

## 🔧 Environment Variables Config / Variabel Lingkungan

Configured inside the docker-compose YAML files:
*Dikonfigurasi di dalam file YAML docker-compose:*

| Variable | Default (Dev Mode) | Description |
|---|---|---|
| `VAULT_ADDR` | `http://vault-kms:8200` | Vault server address |
| `VAULT_TOKEN` | `root` | Vault auth token / Token autentikasi Vault |
| `DB_HOST` | `mysql-kms` | MySQL hostname |
| `DB_PORT` | `3306` | MySQL port |
| `DB_USER` | `root` | MySQL user |
| `DB_PASSWORD` | `root` | MySQL password |
| `DB_NAME` | `enkripsikey` | Database name |
| `JWT_SECRET` | `super_secret_key...` | Secret for JWT signing |

---

## 📂 Project Structure / Struktur Proyek

```text
enkripsikey/
├── backend/                    # Go API Server (Gin Framework)
│   ├── controllers/            # HTTP Request handlers
│   ├── database/               # Database connection (GORM)
│   ├── middleware/             # JWT authentication middleware
│   ├── models/                 # Database models
│   ├── routes/                 # API endpoint routing
│   └── vault/                  # Vault API client wrappers
├── frontend/                   # React Single Page Application
│   ├── src/
│   │   ├── pages/              # React view components
│   │   └── utils/              # API interceptors and utilities
│   └── Caddyfile               # Caddy reverse proxy router
├── docker-compose.prod.yml     # Production mode container config
├── podman-compose.yml          # Development mode container config
├── EnkripsiKey_KMS.postman_collection.json  # Postman test collection
└── README.md
```

