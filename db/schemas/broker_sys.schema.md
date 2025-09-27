# Collection: broker_sys

## Tujuan

Merekam **resource usage** proses `mosquitto.exe` per interval (mis. 1 detik) sebagai
konteks analisis (korelasi CPU/RAM ↔ p95/p99 latency, loss).

## Bentuk Dokumen (contoh)

{
ts_ms: 1695614550000, // epoch ms (awal interval)
cpu_pct: 12.5, // CPU% proses mosquitto.exe
mem_mb: 48.2, // memori RSS proses (MB)
host_cpu_pct: 18.9, // opsional
host_mem_mb: 6144.0, // opsional
run_id: "2025-09-25T12-00_sustained_qos0_200rps"
}

## Field Wajib

- `ts_ms` (int64)
- `cpu_pct` (float)
- `mem_mb` (float)
- `run_id` (string)

## Index (Rencana)

- `{ run_id: 1, ts_ms: 1 }` — join berdasar waktu per run

## Validasi (Rekomendasi)

- `ts_ms` > 0
- `cpu_pct` ∈ [0,100]
- `mem_mb` ≥ 0
