# collector-go — Host Metrics (mosquitto.exe → MongoDB)

Mencatat **CPU%** dan **RAM (MB)** proses `mosquitto.exe` tiap interval (default 1000 ms) ke MongoDB.
Opsional: catat **host CPU%** dan **host memory**.

## ENV yang dipakai

- `RUN_ID` (wajib) — ID eksperimen
- `MONGO_URI` — default `mongodb://127.0.0.1:27017`
- `MONGO_DB_NAME` — default `iot_perf_unram`
- `COLL_BROKER` — default `broker_sys`
- `SAMPLE_INTERVAL_MS` — default `1000`
- `PROC_NAME` — default `mosquitto.exe`
- `INCLUDE_HOST_METRICS` — default `false` (set `true` untuk catat host CPU/mem)
- `BATCH_SAMPLES` — default `10` (flush ke Mongo tiap 10 sampel)

## Build & Run (Windows)

cd apps/collector-go
go mod tidy
go build -o collector.exe
.\collector.exe

Jalankan **Command Prompt as Administrator** tidak wajib untuk komponen ini (hanya perlu untuk pcap).

**Catatan CPU%**: nilai pertama bisa 0 karena metode perhitungan berbasis delta.
Collector mengambil pembacaan awal untuk “priming”, lalu nilai stabil di siklus berikutnya.
