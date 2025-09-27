# CHANGELOG

## 2025-09-25

- Inisialisasi struktur direktori proyek (root, apps, esp32, db, runs, docs, infrastructure).
- Menambahkan placeholder konfigurasi Mosquitto, skema koleksi MongoDB, dan SOP dasar.
- Menetapkan stack: Mosquitto, MongoDB, Go (logger/collector/pcap), Node.js (loadgen).
- Menetapkan metode latensi default: RTT echo (one-way ≈ RTT/2).
