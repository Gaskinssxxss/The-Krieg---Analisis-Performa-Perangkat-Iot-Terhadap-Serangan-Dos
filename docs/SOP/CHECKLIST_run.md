# CHECKLIST Pra-Run & Pasca-Run

## Pra-Run (Infrastruktur & Akses)

- [ ] MongoDB service **Running** (lokal, bind 127.0.0.1).
- [ ] Mosquitto **Running** dengan config yang benar (port 1883).
- [ ] Windows Firewall: rule inbound **TCP/1883** (Profile: Private).
- [ ] Npcap service **Running**; terminal akan dijalankan **as Administrator**.
- [ ] Adapter pcap sesuai (`\Device\NPF_{...}`) dan aktif di SSID testbed.

## Pra-Run (Konfigurasi & ENV)

- [ ] `.env` tersedia dan memuat nilai aktual.
- [ ] `MQTT_BROKER_HOST` menunjuk ke IP broker (mis. 192.168.100.18).
- [ ] `PCAP_IFACE_NAME` sesuai adapter yang dipilih.
- [ ] `PCAP_BPF` sesuai port broker (default `tcp port 1883`).
- [ ] `RUN_ID` **unik** dan dicatat pada `runs/manifest/<run_id>.md`.
- [ ] `TOPIC_NAMESPACE` konsisten dengan publisher (ESP32 + loadgen).

## Pra-Run (Jaringan & RF)

- [ ] PC & (nantinya) ESP32 terhubung ke SSID testbed.
- [ ] Kanal & band sesuai rencana; kondisi ruangan dicatat.
- [ ] Ping ke `MQTT_BROKER_HOST` stabil.

## Pra-Run (Sanity Opsional)

- [ ] _Hello-capture_ pcap: paket umum **> 0** (tanpa filter).
- [ ] _Hello-capture_ dengan BPF: paket MQTT **> 0** saat ada trafik 1883.

## Pasca-Run

- [ ] Hentikan loadgen; tunggu drain 2–3 detik.
- [ ] Hentikan logger, pcap aggregator, dan collector (pastikan flush).
- [ ] Perbarui `runs` → `ended_at_ms`.
- [ ] Simpan ringkasan cepat (durasi, total doc per koleksi, rata throughput).
- [ ] Catat anomali/interferensi di `runs/notes/<run_id>_field-notes.md`.
