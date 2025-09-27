// Perkiraan loss: (max(seq)-min(seq)+1 - count) / (max-min+1)
// Catatan: ini asumsi seq meningkat tanpa loncat ulang.
// Untuk publisher jamak, jalankan per-topic (atau per client_id jika ada).
const DB_NAME = process.env.MONGO_DB_NAME || "iot_perf_unram";
const RUN_ID = process.env.RUN_ID || "<ISI_RUN_ID>";
const dbx = db.getSiblingDB(DB_NAME);

print(`Loss estimation per topic for RUN_ID=${RUN_ID}`);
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
    {
      $project: {
        expected: 1,
        received: 1,
        lost: { $max: [0, { $subtract: ["$expected", "$received"] }] },
        loss_pct: {
          $cond: [
            { $gt: ["$expected", 0] },
            {
              $multiply: [
                {
                  $divide: [
                    { $max: [0, { $subtract: ["$expected", "$received"] }] },
                    "$expected",
                  ],
                },
                100,
              ],
            },
            0,
          ],
        },
      },
    },
    { $sort: { loss_pct: -1 } },
  ])
  .forEach((x) => printjson(x));
