# ESP32 Publisher — Baseline

Publisher fisik untuk baseline uji performa MQTT.

## Library yang dibutuhkan

- AsyncMqttClient (butuh AsyncTCP)
- AsyncTCP
- ArduinoJson (v6+)

## Konfigurasi

Edit bagian **Konfigurasi (EDIT)** di atas sketsa:

- `WIFI_SSID`, `WIFI_PASS`
- `MQTT_HOST`, `MQTT_PORT`
- `TOPIC_NAMESPACE`, `DEVICE_ID`
- `PUB_QOS` (0/1), `INTERVAL_MS`, `PAYLOAD_BYTES`
- `ECHO_EVERY_N` (0 = off; >0 untuk mengirim echo request berkala)

## Topik

- Data: `<TOPIC_NAMESPACE>/data/<DEVICE_ID>`
- Echo (opsional): `<TOPIC_NAMESPACE>/echo/req`

## Catatan

- Field `ts` adalah **epoch ms (UTC)** dari NTP, sehingga cocok bila nanti memakai **ONE_WAY**. Untuk **RTT**, logger akan menggunakan echo response (`<ns>/echo/resp`) dan menghitung RTT/2.
- Payload dipadding agar mendekati `PAYLOAD_BYTES`.
- QoS 1 didukung oleh AsyncMqttClient (aktifkan dengan `PUB_QOS=1`).
