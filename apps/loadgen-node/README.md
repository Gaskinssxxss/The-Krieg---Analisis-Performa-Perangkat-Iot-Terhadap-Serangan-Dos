# Load Generator (Node.js)

Generator beban MQTT dengan profil **sustained** dan **burst**:

- **sustained**: laju stabil per klien.
- **burst**: pada tiap siklus (default 1000 ms), pesan dikirim terkonsentrasi dalam `burst_ms`, lalu idle di sisa waktu — **rata-rata** sama dengan sustained.

## ENV yang dibaca

- `MQTT_BROKER_HOST`, `MQTT_BROKER_PORT` (default 1883)
- `TOPIC_NAMESPACE` (mis. `unram/iot/lab1`)
- `RUN_ID` (tag referensi; tidak dikirim ke broker)
- `LOADGEN_CLIENTS` (default 20), `LOADGEN_RATE_PER_CLIENT` (default 5)
- `LOADGEN_QOS` (0/1, default 0)
- `LOADGEN_PAYLOAD_BYTES` (default 80)
- `LOADGEN_BURST_MS` (default 0 → sustained)
- `LOADGEN_CYCLE_MS` (default 1000)
- `ECHO_EVERY_N` (default 0 → echo OFF; set >0 untuk kirim echo request berkala)

## CLI override (contoh)

node src/index.js --clients 50 --rate 4 --qos 1 --size 150
node src/index.js --burst-ms 300 --cycle-ms 1000
node src/index.js --echo-every 10

## Output topik

- Data: `<TOPIC_NAMESPACE>/data/<client-id>`
- Echo (opsional): `<TOPIC_NAMESPACE>/echo/req`

## Build & Run

cd apps/loadgen-node
npm install
npm start
Stop dengan `Ctrl+C` (graceful shutdown).
