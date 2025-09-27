// mongosh create_indexes.mjs
// ENV: gunakan DB sesuai .env kamu (default iot_perf_unram)
const DB_NAME = process.env.MONGO_DB_NAME || "iot_perf_unram";
const dbx = db.getSiblingDB(DB_NAME);

// ---- runs ----
// Note: Index _id sudah otomatis unik, jadi tidak perlu dibuat lagi.
// (Opsional) tambah index pada started_at_ms untuk pencarian rentang waktu.
try {
  dbx.runs.createIndex({ started_at_ms: 1 });
} catch (e) {
  print(`[WARN] runs.started_at_ms index: ${e.message}`);
}

// ---- mqtt_messages ----
// utama: query per-run per waktu
try {
  dbx.mqtt_messages.createIndex({ run_id: 1, recv_ts_ms: 1 });
} catch (e) {
  print(`[WARN] mqtt_messages.run_id+recv_ts_ms: ${e.message}`);
}
// deteksi gap/loss per topik
try {
  dbx.mqtt_messages.createIndex({ run_id: 1, topic: 1, seq: 1 });
} catch (e) {
  print(`[WARN] mqtt_messages.run_id+topic+seq: ${e.message}`);
}
// opsional: latency queries
try {
  dbx.mqtt_messages.createIndex({ run_id: 1, latency_ms: 1 });
} catch (e) {
  print(`[WARN] mqtt_messages.run_id+latency_ms: ${e.message}`);
}

// ---- broker_sys ----
try {
  dbx.broker_sys.createIndex({ run_id: 1, ts_ms: 1 });
} catch (e) {
  print(`[WARN] broker_sys.run_id+ts_ms: ${e.message}`);
}

// ---- pcap_stats ----
try {
  dbx.pcap_stats.createIndex({ run_id: 1, ts_ms: 1 });
} catch (e) {
  print(`[WARN] pcap_stats.run_id+ts_ms: ${e.message}`);
}

print(`[OK] Index creation attempted on database: ${DB_NAME}`);
