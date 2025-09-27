# Konfigurasi Host Metrics Collector (CPU/RAM mosquitto.exe)

## Variabel Lingkungan yang Dipakai

- `SAMPLE_INTERVAL_MS` → interval sampling (ms), default 1000.
- `RUN_ID` → ID eksperimen aktif.
- `MONGO_URI`, `MONGO_DB_NAME`, `COLL_BROKER` → target MongoDB & koleksi.

## Metrik Dicatat

- `cpu_pct` (proses mosquitto.exe),
- `mem_mb` (proses mosquitto.exe),
- opsional: `host_cpu_pct`, `host_mem_mb`.

## Catatan Operasional

- Jalankan di host yang sama dengan broker, agar proses `mosquitto.exe` terdeteksi.
- Sinkronkan interval dengan window pcap (1000 ms) untuk memudahkan join data.
