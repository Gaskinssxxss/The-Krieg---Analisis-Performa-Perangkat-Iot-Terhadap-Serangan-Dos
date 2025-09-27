# Mosquitto — Catatan Konfigurasi & Service

## 1) Versi & Lokasi

- Versi Mosquitto: **<2.x.x>**
- Lokasi binary: `<C:\Program Files\mosquitto\mosquitto.exe>`
- Lokasi config aktif: `<c:\Users\User\Desktop\ddosprojt\dos\infrastructure\mosquitto\mosquitto.conf>`
- Lokasi log (jika diaktifkan): `<c:\Users\User\Desktop\ddosprojt\dos\infrastructure\mosquitto\logs\>`
- Lokasi persistence: `<c:\Users\User\Desktop\ddosprojt\dos\infrastructure\mosquitto\data\>`

## 2) Mode Run

- Mode: **Service** / **Foreground (manual)** ← _pilih salah satu & isi_
- Perintah start/stop (jika service): `services.msc` → _Mosquitto Broker_
- Catatan: gunakan profil **Private** network di Windows

## 3) Port & Listener

- Port utama: **1883/TCP** (tanpa TLS untuk baseline)
- Bind: `0.0.0.0` (hanya digunakan di jaringan testbed)

## 4) Keamanan (Baseline)

- `allow_anonymous` = **true** (baseline; untuk eksperimen saja)
- Autentikasi/TLS **tidak** digunakan pada baseline

## 5) Logging & $SYS

- `log_type` = **all** (atau minimal: `warning`, `notice`, `error`, `subscribe`, `unsubscribe`, `connect`, `disconnect`)
- `$SYS` aktif, interval: **10 detik**

## 6) Persistence

- `persistence` = **true**
- Folder persistence dipastikan **ada** dan dapat ditulis

## 7) Windows Firewall

- Rule inbound: **TCP/1883** (Profile: **Private**)
- Ditambahkan pada: **<tanggal>**
- Catatan: hanya untuk SSID testbed

## 8) Preflight Broker

- Port 1883 **listening** ✔
- Diuji koneksi lokal (`mqtt://<broker_ip>:1883`) ✔
- File/folder log & persistence **ada** ✔

## 9) Perubahan Terakhir

- <YYYY-MM-DD> — Inisialisasi konfigurasi baseline (tanpa TLS, anonymous on)
- <YYYY-MM-DD> — Update log folder & sys_interval
