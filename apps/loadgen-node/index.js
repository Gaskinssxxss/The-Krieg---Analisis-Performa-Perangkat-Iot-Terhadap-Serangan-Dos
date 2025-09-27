// Load Generator (Node.js) — sustained/burst
// Publikasi MQTT ke <TOPIC_NAMESPACE>/data/<client-id>
// Opsional: echo request ke <TOPIC_NAMESPACE>/echo/req> untuk RTT/2 via logger-go

import "dotenv/config";
import mqtt from "mqtt";
import yargs from "yargs";
import { hideBin } from "yargs/helpers";

// ---------- Helpers ----------
const env = (k, d = null) => process.env[k] ?? (d !== null ? d : undefined);
const envInt = (k, d) => {
  const v = process.env[k];
  if (v === undefined) return d;
  const n = parseInt(v, 10);
  return Number.isFinite(n) ? n : d;
};
const nowMs = () => Date.now();

function sleep(ms) {
  return new Promise((r) => setTimeout(r, ms));
}

function padToSize(obj, targetBytes) {
  // Produksi payload JSON dengan panjang ~targetBytes.
  // Tambah field "pad" jika perlu.
  let s = JSON.stringify(obj);
  let len = Buffer.byteLength(s, "utf8");
  if (targetBytes <= 0 || len >= targetBytes) return obj;
  const padLen = targetBytes - len - 20; // buffer untuk quotes/escape
  if (padLen > 0) {
    obj.pad = "x".repeat(padLen);
  }
  return obj;
}

function makeClientId(i) {
  return `node-${i}`;
}

// ---------- Args / Params ----------
const argv = yargs(hideBin(process.argv))
  .option("clients", { type: "number", default: envInt("LOADGEN_CLIENTS", 20) })
  .option("rate", {
    type: "number",
    default: envInt("LOADGEN_RATE_PER_CLIENT", 5),
    desc: "msg/s per client",
  })
  .option("qos", {
    type: "number",
    default: envInt("LOADGEN_QOS", 0),
    choices: [0, 1],
  })
  .option("size", {
    type: "number",
    default: envInt("LOADGEN_PAYLOAD_BYTES", 80),
  })
  .option("burst-ms", {
    type: "number",
    default: envInt("LOADGEN_BURST_MS", 0),
  })
  .option("cycle-ms", {
    type: "number",
    default: envInt("LOADGEN_CYCLE_MS", 1000),
  })
  .option("echo-every", {
    type: "number",
    default: envInt("ECHO_EVERY_N", 0),
    desc: "kirim echo req setiap N pesan; 0 = off",
  })
  .help().argv;

const HOST = env("MQTT_BROKER_HOST");
const PORT = envInt("MQTT_BROKER_PORT", 1883);
const NS = env("TOPIC_NAMESPACE");
const RUN_ID = env("RUN_ID", "dev");

if (!HOST || !NS) {
  console.error("ENV MQTT_BROKER_HOST dan TOPIC_NAMESPACE wajib diisi.");
  process.exit(1);
}

const CLIENTS = Math.max(1, argv.clients);
const RATE = Math.max(0, argv.rate); // msg/s per client
const QOS = argv.qos;
const SIZE = Math.max(0, argv.size);
const BURST_MS = Math.max(0, argv["burst-ms"]);
const CYCLE_MS = Math.max(1, argv["cycle-ms"]);
const ECHO_EVERY = Math.max(0, argv["echo-every"]);

const DATA_PREFIX = `${NS}/data`;
const ECHO_REQ = `${NS}/echo/req`;

console.log(`[loadgen] broker=${HOST}:${PORT} ns=${NS}`);
console.log(
  `[loadgen] clients=${CLIENTS} rate_per_client=${RATE} qos=${QOS} size=${SIZE}B burst_ms=${BURST_MS} cycle_ms=${CYCLE_MS} echo_every=${ECHO_EVERY}`
);

// ---------- Client Worker ----------
class PubClient {
  constructor(index) {
    this.id = makeClientId(index);
    this.seq = 0n;
    this.echoSeq = 0n;
    this.sentInCycle = 0;
    this.accumulator = 0; // untuk sustained fractional rate
    this.connected = false;
    this.client = null;
  }

  connect() {
    const url = `mqtt://${HOST}:${PORT}`;
    const clientId = `${this.id}-${Math.random().toString(16).slice(2, 8)}`;
    this.client = mqtt.connect(url, {
      clientId,
      clean: true,
      keepalive: 30,
      reconnectPeriod: 2000,
    });
    this.client.on("connect", () => {
      this.connected = true;
      // console.log(`[${this.id}] connected`);
    });
    this.client.on("reconnect", () => {
      // console.log(`[${this.id}] reconnecting...`);
    });
    this.client.on("error", (err) => {
      console.error(`[${this.id}] error:`, err?.message || err);
    });
    this.client.on("close", () => {
      this.connected = false;
    });
  }

  async publish(topic, payloadObj, qos) {
    if (!this.connected) return false;
    const p = padToSize(payloadObj, SIZE);
    const buf = Buffer.from(JSON.stringify(p));
    try {
      // mqtt v5 client publish
      await this.client.publishAsync(topic, buf, { qos });
      return true;
    } catch (e) {
      // fallback ke callback style jika publishAsync belum tersedia
      return new Promise((resolve) => {
        this.client.publish(topic, buf, { qos }, (err) => {
          if (err) resolve(false);
          else resolve(true);
        });
      });
    }
  }

  async publishData() {
    const topic = `${DATA_PREFIX}/${this.id}`;
    const ts = nowMs();
    const seqNum = this.seq++;
    const payload = {
      id: this.id,
      seq: Number(seqNum),
      ts,
      v: Math.floor(Math.random() * 1000),
      meta: { qos: QOS, size: SIZE },
      run_id: RUN_ID,
    };
    return this.publish(topic, payload, QOS);
  }

  async maybePublishEcho() {
    if (ECHO_EVERY <= 0) return;
    // kirim echo setiap N pesan data yang terkirim
    if (Number(this.seq) > 0 && Number(this.seq) % ECHO_EVERY === 0) {
      const t0 = nowMs();
      const es = this.echoSeq++;
      const payload = {
        id: this.id,
        seq: Number(es),
        ts: t0,
        meta: { qos: QOS, size: SIZE },
        run_id: RUN_ID,
      };
      await this.publish(ECHO_REQ, payload, QOS);
    }
  }

  // Mode sustained: gunakan accumulator untuk mendukung fractional rate
  async sustainedTick(deltaMs) {
    const msgsPerMs = RATE / 1000.0;
    this.accumulator += msgsPerMs * deltaMs;
    let toSend = Math.floor(this.accumulator);
    if (toSend <= 0) return 0;

    let sent = 0;
    while (toSend-- > 0) {
      const ok = await this.publishData();
      if (ok) {
        sent++;
        await this.maybePublishEcho();
      }
    }
    this.accumulator -= sent;
    return sent;
  }

  // Mode burst: kirim semua jatah 1 siklus dalam rentang BURST_MS
  async burstCycle() {
    // total jatah per client per siklus
    const msgs = RATE * (CYCLE_MS / 1000.0);
    const quota = Math.floor(msgs);
    if (quota <= 0) return;

    const burstWindow = Math.min(BURST_MS, CYCLE_MS);
    const spacing =
      burstWindow > 0 ? Math.max(1, Math.floor(burstWindow / quota)) : 0;

    for (let i = 0; i < quota; i++) {
      const ok = await this.publishData();
      if (ok) await this.maybePublishEcho();
      if (spacing > 0 && i < quota - 1) {
        await sleep(spacing);
      }
    }
    // sisa siklus idle akan di-handle oleh scheduler di luar
  }

  async disconnect() {
    if (!this.client) return;
    await new Promise((res) => this.client.end(true, {}, res));
  }
}

// ---------- Orchestrator ----------
const clients = Array.from({ length: CLIENTS }, (_, i) => new PubClient(i + 1));
clients.forEach((c) => c.connect());

let running = true;

process.on("SIGINT", async () => {
  if (!running) return;
  running = false;
  console.log("\n[loadgen] SIGINT: draining & disconnecting clients...");
  // beri waktu singkat untuk drain
  await sleep(300);
  await Promise.allSettled(clients.map((c) => c.disconnect()));
  console.log("[loadgen] stopped.");
  process.exit(0);
});

// Scheduler
(async () => {
  if (BURST_MS > 0) {
    // BURST MODE: loop per siklus
    console.log("[loadgen] mode=BURST");
    while (running) {
      const start = nowMs();
      await Promise.allSettled(clients.map((c) => c.burstCycle()));
      const elapsed = nowMs() - start;
      const remain = CYCLE_MS - elapsed;
      if (remain > 0) await sleep(remain);
    }
  } else {
    // SUSTAINED MODE: tick kecil untuk akurasi
    console.log("[loadgen] mode=SUSTAINED");
    const tickMs = 50; // granularity 50ms
    let last = nowMs();
    while (running) {
      const now = nowMs();
      const delta = now - last;
      last = now;
      await Promise.allSettled(clients.map((c) => c.sustainedTick(delta)));
      const wait = Math.max(1, tickMs - (nowMs() - now));
      await sleep(wait);
    }
  }
})();
