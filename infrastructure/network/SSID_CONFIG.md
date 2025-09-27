# SSID & Konfigurasi Jaringan Testbed

## 1) Identitas SSID

- SSID: **<UNRAM-IoT-Testbed>**
- Security: **WPA2/WPA3**
- Password: **<password_testbed>**
- Band: **2.4 GHz** / **5 GHz** ← _pilih sesuai router & ESP32_
- Kanal: **<1 | 6 | 11>** (2.4 GHz) atau **<36/40/44/48 ...>** (5 GHz)
- Alasan pemilihan kanal: **<kanal sepi/interferensi rendah>**

## 2) IP & Subnet

- Subnet: **<192.168.100.0/24>**
- Gateway/AP: **<192.168.100.1>**
- DHCP Range: **<192.168.100.50–192.168.100.150>**
- **Broker (PC) IP (static/DHCP reservation): <192.168.100.18>**
- DNS (opsional): **<8.8.8.8 / lokal>**

## 3) Perangkat & Peran

- PC (Broker + Logger/Collector/Capture): **<Hostname>**, IP **192.168.100.18**
- ESP32 (Publisher fisik): **<esp32-1>**
- Loadgen Node.js: **PC yang sama** (default) / **Host lain** (opsional)

## 4) Kebijakan Penggunaan

- Jaringan **hanya untuk eksperimen**; **tidak** tersambung ke jaringan produksi.
- Jadwal uji disarankan: **<jam sepi, mis. 21:00–23:00>**.

## 5) Checklist Konektivitas

- PC & ESP32 terhubung ke SSID ini ✔
- Ping PC (broker) dari PC sendiri & (nantinya) dari ESP32 ✔
- Port 1883 broker **listening** ✔
