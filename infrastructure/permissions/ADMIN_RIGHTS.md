# Hak Akses & Perizinan (Windows 10 + Npcap)

## 1) Kebutuhan Hak Akses

- Jalankan _packet capture_ (aplikasi pcap/gopacket) dengan **Run as Administrator**.
- Pastikan **Windows user** yang dipakai punya hak admin lokal.

## 2) Layanan & Driver

- **Npcap** Service: status **Running** saat eksperimen.
- Versi terpasang: **1.83** (catat di sini jika berubah).
- Mode kompatibilitas WinPcap: **<aktif/tidak>** (isi sesuai saat instalasi).

## 3) Adapter yang Dipakai

- Nama adapter Npcap (device name):  
  `\Device\NPF_{53BF3FFB-A939-4D65-8820-85F5A74B3D24}`
- Interface label (Windows): **TP-Link Wireless USB Adapter #2**
- IPv4 saat eksperimen: **192.168.100.18** (contoh; sesuaikan jika berubah)

## 4) Firewall & Port

- Rule inbound **TCP/1883** (Profile: **Private**) → **Added**.
- Broker Mosquitto listen di **1883/TCP** (tanpa TLS) untuk testbed.

## 5) Batasan & Etik

- Capture **hanya** pada SSID testbed, **bukan** jaringan produksi.
- Tidak mengaktifkan monitor mode/packet injection.
- Tutup aplikasi capture setelah eksperimen selesai.

## 6) Checklist Pra-Run (Akses)

- [ ] Jalankan CMD/Terminal sebagai **Administrator**
- [ ] Npcap service **Running**
- [ ] Adapter yang dipilih sesuai (`NPF_{GUID}`)
- [ ] Firewall 1883/TCP aktif pada profil **Private**
