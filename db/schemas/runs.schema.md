# Collection: runs

## Tujuan

Menyimpan **manifest** setiap eksperimen (satu dokumen per run) agar seluruh data
(`mqtt_messages`, `broker_sys`, `pcap_stats`) dapat di-_join_ via `run_id`.

## Bentuk Dokumen (contoh)

{
\_id: "2025-09-25T12-00_sustained_qos0_200rps", // == run_id (unik)
started_at_ms: 1695614400000, // epoch ms
ended_at_ms: 1695615000000, // epoch ms (isi saat run selesai)
profile: "baseline" | "sustained" | "burst",
qos: 0 | 1,
rate_msg_per_sec: 200, // target rata-rata
payload_size: 80, // kira-kira ukuran payload (byte)
burst_ms: 0 | 200 | 500, // 0 jika sustained
notes: "Mosquitto 2.x; SSID=lab; channel=6; jarak=2m"
}

## Field Wajib

- `_id` (string) — identik dengan `run_id`, unik per run.
- `started_at_ms` (int64)
- `profile` (string)

## Index (Rencana)

- Default index pada `_id` (unik).

## Validasi (Rekomendasi)

- `_id` non-kosong, `started_at_ms` bilangan > 0.
- `profile` ∈ {baseline, sustained, burst}.
- `qos` ∈ {0,1}.
