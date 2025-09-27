# IoT Performa MQTT (UNRAM) — Testbed Headless

Proyek ini menyiapkan testbed headless untuk menganalisis performa MQTT (latensi, throughput, loss) pada jaringan IoT kampus.

## Komponen Utama
- **Broker:** Eclipse Mosquitto (TCP/1883).
- **Perangkat:** 1× ESP32 (Arduino) sebagai publisher fisik.
- **Beban Sintetis:** Node.js sebagai load generator (publisher virtual).
- **Observabilitas & Logging:** Aplikasi Go untuk:
  - MQTT logger (menghitung latensi, throughput, loss),
  - Host metrics collector (CPU/RAM proses mosquitto.exe),
  - Packet capture aggregator (gopacket/pcap).
- **Penyimpanan Data:** MongoDB (seluruh log dan metrik disimpan terstruktur).

## Alur Data (ringkas)
Publisher (ESP32 dan load generator Node.js) mengirim pesan ke broker Mosquitto.
Aplikasi Go (logger, collector, serta packet capture aggregator) mengobservasi dan
merekam metrik ke MongoDB untuk dianalisis.

## Struktur Direktori (ringkas)
- `apps/loadgen-node` — generator beban (publisher virtual).
- `apps/logger-go` — logger MQTT → koleksi `mqtt_messages`.
- `apps/collector-go` — CPU/RAM broker → koleksi `broker_sys`.
- `apps/pcap-agg-go` — ringkasan paket per detik → koleksi `pcap_stats`.
- `infrastructure/` — konfigurasi Mosquitto, detail SSID/kanal, hak admin capture.
- `db/schemas/` — skema koleksi MongoDB (`runs`, `mqtt_messages`, `broker_sys`, `pcap_stats`).
- `runs/` — manifest eksperimen, catatan lapangan, ringkasan hasil.
- `docs/` — SOP, checklist, dan dokumentasi perubahan.

## Versi Minimum
- Windows 10 (x64), Npcap 1.83
- Go 1.21+, Node.js 18+
- MongoDB Community (lokal, bind 127.0.0.1)
- Mosquitto 2.x (port 1883, tanpa TLS untuk baseline)

## Prinsip Pengukuran
- **Latensi:** default metode RTT echo (one-way ≈ RTT/2).
- **Throughput:** jumlah pesan per detik dari logger.
- **Loss:** mismatch `seq` per topik dan agregat (jendela 1 detik).
- **Konteks:** CPU/RAM broker dan ringkasan paket (packets/s, bytes/s).

## Etika & Batasan
Pengujian dilakukan di testbed terisolasi (SSID khusus), bukan di jaringan produksi.
Beban bersifat terkendali dan terdokumentasi.
