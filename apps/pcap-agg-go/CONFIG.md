# Konfigurasi Packet Capture Aggregator (gopacket/pcap)

## Variabel Lingkungan yang Dipakai

- `PCAP_IFACE_NAME` → Nama adapter Npcap (double backslash di .env).
- `PCAP_BPF` → Filter BPF (default: `tcp port 1883`).
- `PCAP_WINDOW_MS` → Ukuran jendela agregasi (ms), default 1000.
- `PCAP_PROMISCUOUS` → `true/false` (default: true).
- `PCAP_SNAPLEN` → byte per paket (default: 512).
- `RUN_ID` → ID eksperimen aktif.
- `MONGO_URI`, `MONGO_DB_NAME`, `COLL_PCAP` → target MongoDB & koleksi.

## Catatan Operasional

- Jalankan terminal sebagai **Administrator** untuk promiscuous.
- Pastikan adapter mengarah ke SSID testbed yang sama dengan broker.
- Jika port broker berubah, **ubah juga `PCAP_BPF`** agar tetap fokus ke MQTT.
