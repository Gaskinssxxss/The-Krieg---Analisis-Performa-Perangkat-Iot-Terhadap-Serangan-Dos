const DB_NAME = process.env.MONGO_DB_NAME || "iot_perf_unram";
const RUN_ID = process.env.RUN_ID || "<ISI_RUN_ID>";
const dbx = db.getSiblingDB(DB_NAME);

print(`=== SUMMARY for RUN_ID=${RUN_ID} ===`);

// Throughput avg
let total = 0,
  buckets = 0;
dbx.mqtt_messages
  .aggregate([
    { $match: { run_id: RUN_ID } },
    {
      $project: {
        sec: { $toLong: { $floor: { $divide: ["$recv_ts_ms", 1000] } } },
      },
    },
    { $group: { _id: "$sec", msgs: { $sum: 1 } } },
  ])
  .forEach((d) => {
    total += d.msgs;
    buckets++;
  });
const avgTPS = buckets ? total / buckets : 0;

// Latency percentiles
let lat = dbx.mqtt_messages
  .aggregate([
    { $match: { run_id: RUN_ID, latency_ms: { $gte: 0 } } },
    {
      $group: {
        _id: "$run_id",
        p50: { $percentile: { p: [0.5], input: "$latency_ms" } },
        p95: { $percentile: { p: [0.95], input: "$latency_ms" } },
        p99: { $percentile: { p: [0.99], input: "$latency_ms" } },
        cnt: { $sum: 1 },
      },
    },
  ])
  .toArray()[0] || { p50: [null], p95: [null], p99: [null], cnt: 0 };

// Loss agregat (approksimasi): rata-rata tertimbang per-topic
let lossAgg = { lost: 0, expected: 0 };
dbx.mqtt_messages
  .aggregate([
    { $match: { run_id: RUN_ID, seq: { $type: "number" } } },
    {
      $group: {
        _id: "$topic",
        minSeq: { $min: "$seq" },
        maxSeq: { $max: "$seq" },
        count: { $sum: 1 },
      },
    },
    {
      $project: {
        expected: { $add: [{ $subtract: ["$maxSeq", "$minSeq"] }, 1] },
        received: "$count",
      },
    },
  ])
  .forEach((d) => {
    const lost = Math.max(0, d.expected - d.received);
    lossAgg.lost += lost;
    lossAgg.expected += d.expected;
  });
const lossPct = lossAgg.expected ? (lossAgg.lost / lossAgg.expected) * 100 : 0;

// Broker CPU (mean approx)
let cpuSum = 0,
  cpuN = 0;
dbx.broker_sys
  .aggregate([
    { $match: { run_id: RUN_ID } },
    { $group: { _id: null, cpu: { $avg: "$cpu_pct" } } },
  ])
  .forEach((d) => {
    cpuSum = d.cpu;
    cpuN = 1;
  });

printjson({
  run_id: RUN_ID,
  throughput_avg_msg_per_s: Number(avgTPS.toFixed(2)),
  latency_ms: {
    p50: lat.p50?.[0],
    p95: lat.p95?.[0],
    p99: lat.p99?.[0],
    samples: lat.cnt,
  },
  loss_pct: Number(lossPct.toFixed(3)),
  broker_cpu_pct_avg: cpuN ? Number(cpuSum.toFixed(2)) : null,
});
