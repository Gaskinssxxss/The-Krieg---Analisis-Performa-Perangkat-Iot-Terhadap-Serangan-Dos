# pcap-agg-go

Packet capture headless (Npcap + gopacket/pcap) → agregasi per detik → MongoDB.

## ENV yang dipakai

- `RUN_ID` (wajib, unik per eksperimen)
- `MONGO_URI` (mis. `mongodb://127.0.0.1:27017`)
- `MONGO_DB_NAME` (mis. `iot_perf_unram`)
- `COLL_PCAP` (default `pcap_stats`)
- `PCAP_IFACE_NAME` (mis. `\\Device\\NPF_{GUID}` — **double backslash** di `.env`)
- `PCAP_BPF` (default `tcp port 1883`)
- `PCAP_WINDOW_MS` (default `1000`)
- `PCAP_PROMISCUOUS` (default `true`)
- `PCAP_SNAPLEN` (default `512`)
- `IFACE_LABEL` (opsional, label cantik untuk disimpan di dokumen; default kosong)

## Build & Run (Windows, cmd as Administrator)

cd apps/pcap-agg-go
go mod tidy
go build -o pcap-agg.exe
.\pcap-agg.exe

Hentikan dengan `Ctrl+C` (akan flush batch terakhir ke MongoDB).
