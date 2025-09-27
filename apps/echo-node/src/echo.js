import "dotenv/config";
import mqtt from "mqtt";

const HOST = process.env.MQTT_BROKER_HOST;
const PORT = parseInt(process.env.MQTT_BROKER_PORT ?? "1883", 10);
const NS = process.env.TOPIC_NAMESPACE;
const SUB_QOS = parseInt(process.env.SUB_QOS ?? "0", 10);
const PUB_QOS = parseInt(process.env.PUB_QOS ?? "0", 10);

if (!HOST || !NS) {
  console.error("ENV MQTT_BROKER_HOST dan TOPIC_NAMESPACE wajib diisi");
  process.exit(1);
}
const REQ = `${NS}/echo/req`;
const RESP = `${NS}/echo/resp`;

const url = `mqtt://${HOST}:${PORT}`;
const client = mqtt.connect(url, {
  clientId: `echo-${Math.random().toString(16).slice(2, 8)}`,
  clean: true,
  keepalive: 30,
  reconnectPeriod: 2000,
});

client.on("connect", () => {
  client.subscribe(REQ, { qos: SUB_QOS }, (err) => {
    if (err) console.error("subscribe error:", err.message);
    else
      console.log(
        `echo-node subscribed: ${REQ} (qos=${SUB_QOS}) → will publish to ${RESP}`
      );
  });
});

client.on("message", (topic, payload) => {
  if (topic !== REQ) return;
  // Pantulkan payload apa adanya ke RESP (tetap mempertahankan "ts"/t0)
  client.publish(RESP, payload, { qos: PUB_QOS }, (err) => {
    if (err) console.error("publish error:", err.message);
  });
});

client.on("error", (e) => console.error("mqtt error:", e?.message || e));
