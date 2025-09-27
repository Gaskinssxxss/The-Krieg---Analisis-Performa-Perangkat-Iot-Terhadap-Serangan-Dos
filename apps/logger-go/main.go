package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// ---------------- ENV helpers ----------------

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
func getenvInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return def
}
func getenvBool(key string, def bool) bool {
	if v := os.Getenv(key); v != "" {
		switch strings.ToLower(v) {
		case "1", "true", "yes", "y":
			return true
		case "0", "false", "no", "n":
			return false
		}
	}
	return def
}

// ---------------- Types ----------------

type payloadMeta struct {
	QoS  *int `json:"qos,omitempty"`
	Size *int `json:"size,omitempty"`
}
type dataPayload struct {
	ID   *string      `json:"id,omitempty"`
	Seq  *int64       `json:"seq,omitempty"`
	TS   *int64       `json:"ts,omitempty"`   // epoch ms (ONE_WAY) atau t0 (RTT)
	V    interface{}  `json:"v,omitempty"`    // dummy value, fleksibel
	Meta *payloadMeta `json:"meta,omitempty"` // qos/size opsional
}

// dokumen Mongo yang ditulis ke mqtt_messages
// catatan: kita pakai bson.D di runtime agar field kosong bisa di-skip
type msgDoc struct {
	recvTS    int64
	sendTS    *int64
	topic     string
	clientID  *string
	seq       *int64
	qos       *int
	size      *int
	latencyMS *int64
	runID     string
}

// ---------------- Helpers ----------------

func nowMS() int64 { return time.Now().UTC().UnixMilli() }

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func makeClientID(prefix string) string {
	if prefix == "" {
		prefix = "logger"
	}
	return fmt.Sprintf("%s-%s", prefix, randomHex(6))
}

func toBson(d msgDoc) bson.D {
	doc := bson.D{
		{"recv_ts_ms", d.recvTS},
		{"topic", d.topic},
		{"run_id", d.runID},
		{"inserted_at_ms", nowMS()},
	}
	if d.sendTS != nil {
		doc = append(doc, bson.E{Key: "send_ts_ms", Value: *d.sendTS})
	}
	if d.clientID != nil && *d.clientID != "" {
		doc = append(doc, bson.E{Key: "client_id", Value: *d.clientID})
	}
	if d.seq != nil {
		doc = append(doc, bson.E{Key: "seq", Value: *d.seq})
	}
	if d.qos != nil {
		doc = append(doc, bson.E{Key: "qos", Value: *d.qos})
	}
	if d.size != nil {
		doc = append(doc, bson.E{Key: "payload_size", Value: *d.size})
	}
	if d.latencyMS != nil && *d.latencyMS >= 0 {
		doc = append(doc, bson.E{Key: "latency_ms", Value: *d.latencyMS})
	}
	return doc
}

// ---------------- Main ----------------

func main() {
	_ = godotenv.Load()

	// ENV
	runID := os.Getenv("RUN_ID")
	if runID == "" {
		log.Fatal("ENV RUN_ID wajib diisi")
	}
	ns := os.Getenv("TOPIC_NAMESPACE")
	if ns == "" {
		log.Fatal("ENV TOPIC_NAMESPACE wajib diisi (mis. unram/iot/lab1)")
	}
	latencyMethod := strings.ToUpper(getenv("LATENCY_METHOD", "RTT")) // RTT | ONE_WAY

	host := os.Getenv("MQTT_BROKER_HOST")
	if host == "" {
		log.Fatal("ENV MQTT_BROKER_HOST wajib diisi")
	}
	port := getenvInt("MQTT_BROKER_PORT", 1883)
	subQoS := byte(getenvInt("SUB_QOS", 0))
	clientID := getenv("MQTT_CLIENT_ID", makeClientID("logger"))

	mongoURI := getenv("MONGO_URI", "mongodb://127.0.0.1:27017")
	dbName := getenv("MONGO_DB_NAME", "iot_perf_unram")
	collName := getenv("COLL_MSG", "mqtt_messages")
	batchSize := getenvInt("BATCH_DOCS", 200)

	// Topics
	dataTopic := fmt.Sprintf("%s/data/#", ns)
	echoRespTopic := fmt.Sprintf("%s/echo/resp", ns) // jika tidak ada echo, tetap aman

	log.Printf("[logger] RUN_ID=%s broker=%s:%d ns=%s method=%s qos=%d batch=%d clientID=%s",
		runID, host, port, ns, latencyMethod, subQoS, batchSize, clientID)

	// Mongo connect
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	mc, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		log.Fatalf("Mongo connect error: %v", err)
	}
	defer func() { _ = mc.Disconnect(context.Background()) }()
	coll := mc.Database(dbName).Collection(collName)

	// Batch buffer
	batch := make([]interface{}, 0, batchSize)
	flush := func() {
		if len(batch) == 0 {
			return
		}
		ctxFlush, cancelFlush := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancelFlush()
		_, err := coll.InsertMany(ctxFlush, batch)
		if err != nil {
			log.Printf("WARN: InsertMany gagal (%d dok): %v. Coba insert satuan.", len(batch), err)
			for _, doc := range batch {
				_, _ = coll.InsertOne(context.Background(), doc)
			}
		}
		log.Printf("Flush %d dok → MongoDB", len(batch))
		batch = batch[:0]
	}

	// MQTT client
	opts := mqtt.NewClientOptions()
	opts.AddBroker(fmt.Sprintf("tcp://%s:%d", host, port))
	opts.SetClientID(clientID)
	opts.SetKeepAlive(30 * time.Second)
	opts.SetAutoReconnect(true)
	opts.SetConnectRetry(true)
	opts.SetConnectRetryInterval(3 * time.Second)
	opts.SetOrderMatters(false) // biar callback bisa paralel

	// Message handler (shared)
	onMessage := func(client mqtt.Client, msg mqtt.Message) {
		recv := nowMS()
		topic := msg.Topic()
		payload := msg.Payload()

		// default parsing JSON (toleran)
		var dp dataPayload
		if len(payload) > 0 {
			_ = json.Unmarshal(payload, &dp) // jika gagal, dp tetap kosong
		}

		// nilai default untuk dokumen
		var clientID *string
		if dp.ID != nil && *dp.ID != "" {
			clientID = dp.ID
		}
		var seq *int64 = dp.Seq
		var qos *int
		var size *int
		if dp.Meta != nil {
			qos = dp.Meta.QoS
			size = dp.Meta.Size
		} else {
			// isi size dari len(payload) jika meta.size tak ada
			sz := len(payload)
			size = &sz
		}

		var sendTS *int64 = dp.TS
		var latency *int64

		// Hitung latency sesuai metode / jenis topik
		switch strings.ToUpper(latencyMethod) {
		case "RTT":
			// Untuk RTT, kita expect echo response di <ns>/echo/resp yang memuat t0 pada field "ts"
			if topic == echoRespTopic && dp.TS != nil {
				rtt := recv - *dp.TS
				if rtt < 0 {
					// clock skew atau kesalahan t0, abaikan latency
				} else {
					half := rtt / 2
					latency = &half
				}
			} else if dp.TS != nil && strings.Contains(topic, "/data/") {
				// fallback: jika publisher mengirim ts di data, kita bisa simpan ONE_WAY juga
				ow := recv - *dp.TS
				if ow >= 0 {
					latency = &ow
				}
			}
		default: // ONE_WAY
			if dp.TS != nil {
				ow := recv - *dp.TS
				if ow >= 0 {
					latency = &ow
				}
			}
		}

		doc := msgDoc{
			recvTS:    recv,
			sendTS:    sendTS,
			topic:     topic,
			clientID:  clientID,
			seq:       seq,
			qos:       qos,
			size:      size,
			latencyMS: latency,
			runID:     runID,
		}
		batch = append(batch, toBson(doc))
		if len(batch) >= batchSize {
			flush()
		}
	}

	opts.OnConnect = func(c mqtt.Client) {
		if token := c.Subscribe(dataTopic, subQoS, onMessage); token.Wait() && token.Error() != nil {
			log.Printf("ERROR subscribe data: %v", token.Error())
		} else {
			log.Printf("Subscribed: %s (qos=%d)", dataTopic, subQoS)
		}
		// echo resp opsional (untuk RTT)
		if token := c.Subscribe(echoRespTopic, subQoS, onMessage); token.Wait() && token.Error() != nil {
			log.Printf("WARN subscribe echo resp: %v (lanjut tanpa echo)", token.Error())
		} else {
			log.Printf("Subscribed: %s (qos=%d)", echoRespTopic, subQoS)
		}
	}

	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		log.Fatalf("MQTT connect error: %v", token.Error())
	}
	log.Println("[logger] connected & subscribing…")

	// Signals
	sigc := make(chan os.Signal, 1)
	signal.Notify(sigc, os.Interrupt, syscall.SIGTERM)

	// Heartbeat (log ringan tiap 30s)
	hb := time.NewTicker(30 * time.Second)
	defer hb.Stop()

loop:
	for {
		select {
		case <-sigc:
			log.Println("Signal diterima, shutdown…")
			break loop
		case <-hb.C:
			log.Printf("heartbeat: buffer=%d", len(batch))
		}
	}

	flush()
	client.Disconnect(250)
	log.Println("[logger] selesai.")
}