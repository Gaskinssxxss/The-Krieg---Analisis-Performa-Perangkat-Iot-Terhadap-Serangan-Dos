# logger-go — MQTT → MongoDB (latency/throughput/loss)

Subscriber headless yang merekam pesan MQTT ke MongoDB dan menghitung latency:

- **ONE_WAY**: `latency_ms = recv_ts_ms - ts` (butuh `ts` dari publisher)
- **RTT**: untuk pesan echo response (`<ns>/echo/resp`) dengan payload memuat `t0` (epoch ms),
  dihitung `latency_ms = (recv_ts_ms - t0) / 2`

> Loss dihitung di fase analisis (dari gap `seq`), throughput dihitung per detik dari `recv_ts_ms`.

## ENV yang dipakai

- `RUN_ID` (wajib) — ID eksperimen
- `MQTT_BROKER_HOST` (wajib), `MQTT_BROKER_PORT` (default `1883`)
- `TOPIC_NAMESPACE` (wajib), contoh: `unram/iot/lab1`
- `LATENCY_METHOD` — `RTT` (default) atau `ONE_WAY`
- `MONGO_URI` — default `mongodb://127.0.0.1:27017`
- `MONGO_DB_NAME` — default `iot_perf_unram`
- `COLL_MSG` — default `mqtt_messages`
- `BATCH_DOCS` — default `200` (flush insert tiap N dokumen)
- `MQTT_CLIENT_ID` — opsional (default auto)
- `SUB_QOS` — default `0` (QoS subscribe)

## Topik yang disubscribe

- Data: `<TOPIC_NAMESPACE>/data/#`
- Echo (opsional untuk RTT): `<TOPIC_NAMESPACE>/echo/resp`

## Payload (disarankan)

```json
{
  "id": "node-1",
  "seq": 12345,
  "ts": 1695614550123, // epoch ms (ONE_WAY) atau t0 untuk RTT
  "v": 42,
  "meta": { "qos": 0, "size": 80 }
}
```

cd apps/logger-go
go mod tidy
go build -o logger.exe
.\logger.exe

Stop dengan Ctrl+C. Logger akan flush batch terakhir ke Mongo.
