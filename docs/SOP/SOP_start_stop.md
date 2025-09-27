# SOP — Start/Stop Satu Run

## 0) Pra-syarat

- `.env` sudah diisi nilai aktual (host broker, RUN_ID, adapter pcap, dll).
- File **manifest** untuk run ini sudah dibuat dan disimpan di `runs/manifest/`.
- Jalankan terminal **Run as Administrator** (untuk capture).

## 1) Start Sequence (urutan wajib)

1. **MongoDB** — pastikan service berjalan (bind 127.0.0.1).
2. **Manifest** — buka file manifest run; verifikasi parameter & tulis waktu mulai (local).
3. **Mosquitto (broker)** — jalankan (service atau foreground) dengan config yang disepakati.
4. **Host Metrics Collector (collector-go)** — mulai sampling CPU/RAM `mosquitto.exe` (interval 1000ms) dan pastikan menulis ke koleksi `broker_sys` dengan `run_id` yang benar.
5. **Packet Capture Aggregator (pcap-agg-go)** — pilih adapter Npcap yang benar; aktifkan BPF `tcp port 1883`; window 1000ms; pastikan menulis ke `pcap_stats`.
6. **MQTT Logger (logger-go)** — subscribe namespace data; mode latency `RTT`; tulis ke `mqtt_messages`.
7. **ESP32 Publisher** — jalankan baseline (1 msg/s).
8. **Load Generator (loadgen-node)** — jalankan sesuai profil run (baseline/sustained/burst).

> **Warm-up**: biarkan sistem berjalan **60 detik** sebelum menghitung durasi resmi.

## 2) Selama Run

- Jangan memindahkan perangkat/antenna/posisi router.
- Pantau singkat: dokumen bertambah di `mqtt_messages`, `broker_sys`, `pcap_stats`.
- Catat anomali di `runs/notes/<RUN_ID>_field-notes.md` (waktu kejadian & deskripsi).

## 3) Stop Sequence (urutan aman)

1. **Hentikan load generator** dan tunggu **drain 2–3 detik**.
2. **Stop ESP32** (jika perlu).
3. **Hentikan logger-go**, **pcap-agg-go**, **collector-go** (pastikan flush selesai).
4. **Update manifest**: isi `ended_at_ms` dan durasi resmi (menit).
5. **Quick summary**: tulis angka ringkas (jumlah dokumen/menit, throughput rata-rata) di `runs/summaries/<RUN_ID>.md`.

## 4) Pasca-Run

- Verifikasi tidak ada proses capture/logging yang tertinggal.
- Simpan perubahan pada `docs/CHANGELOG.md` bila ada perubahan konfigurasi signifikan.
- Backup database (opsional) jika ini run penting.

## 5) Penanganan Masalah (ringkas)

- **Tidak ada data masuk**: cek koneksi broker, topik subscribe, dan `RUN_ID` konsisten di semua app.
- **pcap 0 paket**: pastikan adapter benar, BPF sesuai port, dan terminal admin.
- **CPU host tinggi**: turunkan rate atau jumlah klien loadgen; jalankan ulang run.
