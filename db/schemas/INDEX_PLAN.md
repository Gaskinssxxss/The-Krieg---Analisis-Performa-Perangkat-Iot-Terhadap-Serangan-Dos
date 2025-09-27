# Rencana Index MongoDB

> Index akan dibuat **saat implementasi**, bukan sekarang. Dokumen ini hanya daftar rencana.

## runs

- (default) `_id` unique index

## mqtt_messages

- `{ run_id: 1, recv_ts_ms: 1 }`
- `{ run_id: 1, topic: 1, seq: 1 }`

## broker_sys

- `{ run_id: 1, ts_ms: 1 }`

## pcap_stats

- `{ run_id: 1, ts_ms: 1 }`
