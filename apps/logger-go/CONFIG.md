# Konfigurasi MQTT Logger → MongoDB

## Variabel Lingkungan yang Dipakai

- `MQTT_BROKER_HOST`, `MQTT_BROKER_PORT` → endpoint broker Mosquitto.
- `TOPIC_NAMESPACE` → prefix topik data (mis. `unram/iot/lab1`).
- `LATENCY_METHOD` → `RTT` (default) atau `ONE_WAY`.
- `RUN_ID` → ID eksperimen aktif.
- `MONGO_URI`, `MONGO_DB_NAME`, `COLL_MSG` → target MongoDB & koleksi.

## Skema Field (ringkas)

- `recv_ts_ms`, `send_ts_ms` (atau `t0` bila RTT), `topic`, `client_id`, `seq`, `qos`, `payload_size`, `latency_ms`, `run_id`.

## Catatan Operasional

- `LATENCY_METHOD=RTT` tidak memerlukan sinkronisasi jam device ↔ host.
- Pastikan `TOPIC_NAMESPACE` konsisten dengan publisher (ESP32 & loadgen).
