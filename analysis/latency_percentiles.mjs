// Latency percentiles untuk satu RUN_ID
const DB_NAME = process.env.MONGO_DB_NAME || "iot_perf_unram";
const RUN_ID = process.env.RUN_ID || "<ISI_RUN_ID>";
const dbx = db.getSiblingDB(DB_NAME);

// Aggregat keseluruhan (hanya dokumen yang punya latency_ms)
print(`Latency percentiles (overall) for RUN_ID=${RUN_ID}`);
dbx.mqtt_messages
  .aggregate([
    { $match: { run_id: RUN_ID, latency_ms: { $gte: 0 } } },
    {
      $group: {
        _id: "$run_id",
        p50: { $percentile: { p: [0.5], input: "$latency_ms" } },
        p95: { $percentile: { p: [0.95], input: "$latency_ms" } },
        p99: { $percentile: { p: [0.99], input: "$latency_ms" } },
        count: { $sum: 1 },
      },
    },
  ])
  .forEach((x) => printjson(x));

// Opsional: per topic
print(`\nLatency percentiles per topic for RUN_ID=${RUN_ID}`);
dbx.mqtt_messages
  .aggregate([
    { $match: { run_id: RUN_ID, latency_ms: { $gte: 0 } } },
    {
      $group: {
        _id: "$topic",
        p50: { $percentile: { p: [0.5], input: "$latency_ms" } },
        p95: { $percentile: { p: [0.95], input: "$latency_ms" } },
        p99: { $percentile: { p: [0.99], input: "$latency_ms" } },
        count: { $sum: 1 },
      },
    },
    { $sort: { count: -1 } },
  ])
  .forEach((x) => printjson(x));
