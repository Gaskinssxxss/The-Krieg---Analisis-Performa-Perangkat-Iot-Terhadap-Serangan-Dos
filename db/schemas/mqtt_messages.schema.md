# Collection: mqtt_messages

## Tujuan

Menyimpan **pesan yang diterima logger** beserta metrik per pesan
(terutama timestamp & latency) untuk analisis throughput, latency, dan loss.

## Bentuk Dokumen (contoh)

{
recv_ts_ms: 1695614550123, // waktu diterima logger (epoch ms, UTC)
send_ts_ms: 1695614550108, // waktu dikirim publisher (one-way) ATAU t0 (RTT)
topic: "unram/iot/lab1/data/node-1",
client_id: "node-1",
seq: 123456, // penomoran menaik per client
qos: 0, // 0 atau 1
payload_size: 82, // bytes
latency_ms: 15, // one-way atau RTT/2 (sesuai metode)
run_id: "2025-09-25T12-00_sustained_qos0_200rps"
}

## Field Wajib

- `recv_ts_ms` (int64)
- `topic` (string)
- `run_id` (string)

## Field Opsional tetapi Direkomendasikan

- `send_ts_ms` (int64) — jika metode ONE_WAY; jika **RTT**, berisi t0.
- `client_id` (string), `seq` (int64), `qos` (int32), `payload_size` (int32)
- `latency_ms` (int32) — dihitung di logger

## Index (Rencana)

- `{ run_id: 1, recv_ts_ms: 1 }` — query rentang waktu per run (utama)
- `{ run_id: 1, topic: 1, seq: 1 }`— deteksi **gap**/loss per topik

## Validasi (Rekomendasi)

- `recv_ts_ms` > 0
- `qos` ∈ {0,1}
- `latency_ms` ≥ 0 (jika diisi)
