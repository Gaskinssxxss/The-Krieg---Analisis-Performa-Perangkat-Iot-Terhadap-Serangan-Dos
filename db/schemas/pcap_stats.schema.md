# Collection: pcap_stats

## Tujuan

Menyimpan **ringkasan capture jaringan** per jendela waktu (mis. 1 detik):
jumlah paket, total byte, dan (opsional) hitungan paket MQTT sesuai filter.

## Bentuk Dokumen (contoh)

{
ts_ms: 1695614550000, // epoch ms (awal window)
window_ms: 1000,
iface: "Wi-Fi", // label antarmuka (opsional)
packets: 220, // total paket pada window
bytes: 182000, // total byte pada window
mqtt_packets: 180, // opsional (sesuai BPF)
run_id: "2025-09-25T12-00_sustained_qos0_200rps"
}

## Field Wajib

- `ts_ms` (int64)
- `window_ms` (int32)
- `packets` (int32)
- `bytes` (int64)
- `run_id` (string)

## Field Opsional

- `iface` (string)
- `mqtt_packets` (int32)

## Index (Rencana)

- `{ run_id: 1, ts_ms: 1 }` — join waktu per run

## Validasi (Rekomendasi)

- `window_ms` > 0
- `packets` ≥ 0, `bytes` ≥ 0
