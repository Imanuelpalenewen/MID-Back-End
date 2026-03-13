# MID Backend – REST API dengan Go & JWT

Proyek ini adalah implementasi REST API sederhana menggunakan **Go (Golang)** dengan autentikasi berbasis **JWT (JSON Web Token)** dan database **MySQL via XAMPP**. Dibuat sebagai tugas MID mata kuliah Back End.

---

## 🛠️ Tech Stack

- **Language**: Go (Golang)
- **Database**: MySQL (XAMPP)
- **Auth**: JWT (`golang-jwt/jwt/v5`)
- **Testing**: Postman

---

## ⚙️ Setup & Menjalankan

### 1. Siapkan Database XAMPP
Buat database bernama `mid_db` dan pastikan tabel berikut tersedia:

**Tabel `login_account`**
```sql
CREATE TABLE login_account (
    USER VARCHAR(100) PRIMARY KEY,
    PASS VARCHAR(100) NOT NULL,
    ROLE VARCHAR(50) NOT NULL -- nilai: 'Admin' atau 'user'
);
```

**Tabel `users`**
```sql
CREATE TABLE users (
    USER_ID INT AUTO_INCREMENT PRIMARY KEY,
    USER VARCHAR(100) NOT NULL,
    ROLE VARCHAR(50) NOT NULL
);
```

### 2. Konfigurasi `.env`

Buat file `.env` di root folder proyek, lalu isi sesuai kebutuhan:

```env
# Format DSN: username:password@tcp(host:port)/nama_database?parseTime=true
DSN=YOUR_DB_USER:YOUR_DB_PASS@tcp(127.0.0.1:3306)/YOUR_DB_NAME?parseTime=true

# Secret key untuk menandatangani JWT token (bebas, gunakan string yang kuat)
JWT_KEY=YOUR_SECRET_KEY
```

> ⚠️ File `.env` **tidak akan di-push ke GitHub** (sudah ada di `.gitignore`). Jangan pernah commit file ini.

### 3. Jalankan Server
```bash
go run main.go
```
Server berjalan di `http://localhost:8080`

---

## 📡 Endpoints

### `POST /login`

Login dan dapatkan JWT token.

**Request Body (JSON):**
```json
{
  "user": "admin1",
  "pass": "password123"
}
```

**Response Sukses (200):**
```json
{
  "code": 200,
  "message": "Login Success",
  "token": "<JWT_TOKEN>"
}
```

**Flow:** Server membaca body → query ke tabel `login_account` → cocokkan password → jika valid, generate JWT berisi `user_id` dan `role` → kembalikan token.

---

### `POST /change_password`

Ubah password user yang sedang login. **Butuh token.**

**Header:**
```
Authorization: Bearer <JWT_TOKEN>
```

**Request Body (JSON):**
```json
{
  "old_password": "password123",
  "new_password": "newpassword456"
}
```

**Response Sukses (200):**
```json
{
  "code": 200,
  "message": "Password Updated"
}
```

**Flow:** Middleware validasi token → ambil `user_id` dari claim token → cocokkan `old_password` dengan DB → jika cocok, UPDATE password di tabel `login_account`.

---

### `GET /users_list`

Tampilkan daftar semua user. **Hanya bisa diakses oleh role `Admin`.**

**Header:**
```
Authorization: Bearer <JWT_TOKEN>
```

**Response Sukses – role Admin (200):**
```json
[
  { "user_id": 1, "username": "admin1", "role": "Admin" },
  { "user_id": 2, "username": "budi",   "role": "user" }
]
```

**Response Gagal – role bukan Admin (401):**
```json
{
  "code": 401,
  "message": "Unauthorized"
}
```

**Flow:** Middleware validasi token → handler baca claim `role` dari token → jika role bukan `Admin`, kembalikan 401 Unauthorized → jika Admin, query semua data dari tabel `users` → kembalikan sebagai JSON array.

---

## 🔐 Cara Uji di Postman

1. **Login** → `POST http://localhost:8080/login` dengan body JSON `user` & `pass`
2. **Copy token** dari response field `"token"`
3. Untuk endpoint yang butuh auth, buka tab **Authorization** → pilih **Bearer Token** → paste token
4. Uji **change_password** dengan body `old_password` & `new_password`
5. Uji **users_list** dengan token ber-role `Admin` (harus tampil list) dan token ber-role `user` (harus 401)

---

## 📁 Struktur Proyek

```
MID/
├── handlers/
│   ├── LoginHandler.go      # Handler login + helper GenerateJWT & ValidateToken
│   ├── PasswordHandler.go   # Handler change password
│   └── UserHandler.go       # Handler users_list (role-based access)
├── middlewares/
│   └── Auth.go              # Middleware validasi JWT Bearer token
├── routes/
│   └── web.go               # Registrasi semua route
├── main.go                  # Entry point
├── go.mod
└── .env                     # Konfigurasi DSN & JWT_KEY
```
