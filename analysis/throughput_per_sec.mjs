const DB_NAME = process.env.MONGO_DB_NAME || "iot_perf_unram";
const RUN_ID = process.env.RUN_ID || "<ISI_RUN_ID>";
const dbx = db.getSiblingDB(DB_NAME);

// bucket per detik berdasarkan recv_ts_ms
print(`Throughput per second for RUN_ID=${RUN_ID}`);
const cur = dbx.mqtt_messages.aggregate([
  { $match: { run_id: RUN_ID } },
  {
    $project: {
      sec: { $toLong: { $floor: { $divide: ["$recv_ts_ms", 1000] } } },
    },
  },
  { $group: { _id: "$sec", msgs: { $sum: 1 } } },
  { $sort: { _id: 1 } },
]);

let total = 0,
  buckets = 0;
cur.forEach((d) => {
  printjson(d);
  total += d.msgs;
  buckets++;
});
print(
  `\nAvg throughput (msg/s): ${buckets ? (total / buckets).toFixed(2) : 0}`
);
