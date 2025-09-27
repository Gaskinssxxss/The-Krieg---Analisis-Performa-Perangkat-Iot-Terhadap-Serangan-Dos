package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
	"github.com/google/gopacket/pcap"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// -------- ENV helpers --------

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

// -------- Mongo types --------

type PcapStatDoc struct {
	TSMS       int64  `bson:"ts_ms"`
	WindowMS   int32  `bson:"window_ms"`
	IFace      string `bson:"iface,omitempty"`
	Packets    int32  `bson:"packets"`
	Bytes      int64  `bson:"bytes"`
	MQTTPkts   int32  `bson:"mqtt_packets,omitempty"`
	RunID      string `bson:"run_id"`
	InsertedAt int64  `bson:"inserted_at_ms"`
}

// -------- Aggregator --------

// windowAgg menampung hitungan untuk satu window
type windowAgg struct {
	start   time.Time
	pkts    int32
	bytes   int64
	mqttpk  int32
}

func (w *windowAgg) reset(start time.Time) {
	w.start = start
	w.pkts = 0
	w.bytes = 0
	w.mqttpk = 0
}

func nowUTC() time.Time { return time.Now().UTC() }

// -------- MQTT detector --------

// isMQTTPacket heuristik: ada layer TCP dan salah satu port = 1883
func isMQTTPacket(pkt gopacket.Packet) bool {
	tcpLayer := pkt.Layer(layers.LayerTypeTCP)
	if tcpLayer == nil {
		return false
	}
	tcp := tcpLayer.(*layers.TCP)
	return tcp.SrcPort == 1883 || tcp.DstPort == 1883
}

// captureBytes: prefer on-wire length; fallback ke captured length
func captureBytes(pkt gopacket.Packet) int64 {
	ci := pkt.Metadata().CaptureInfo
	if ci.Length > 0 {
		return int64(ci.Length)
	}
	if ci.CaptureLength > 0 {
		return int64(ci.CaptureLength)
	}
	return int64(len(pkt.Data()))
}

// -------- main --------

func main() {
	// Load .env if present (optional)
	_ = godotenv.Load()

	// Read ENV
	runID := os.Getenv("RUN_ID")
	if runID == "" {
		log.Fatal("ENV RUN_ID wajib diisi (unik per eksperimen)")
	}
	mongoURI := getenv("MONGO_URI", "mongodb://127.0.0.1:27017")
	dbName := getenv("MONGO_DB_NAME", "iot_perf_unram")
	collName := getenv("COLL_PCAP", "pcap_stats")

	iface := os.Getenv("PCAP_IFACE_NAME")
	if iface == "" {
		log.Fatal("ENV PCAP_IFACE_NAME wajib diisi (\\Device\\NPF_{GUID})")
	}
	ifaceLabel := getenv("IFACE_LABEL", "") // optional

	bpf := getenv("PCAP_BPF", "tcp port 1883")
	windowMS := getenvInt("PCAP_WINDOW_MS", 1000)
	if windowMS <= 0 {
		log.Fatal("PCAP_WINDOW_MS harus > 0")
	}
	promisc := getenvBool("PCAP_PROMISCUOUS", true)
	snaplen := getenvInt("PCAP_SNAPLEN", 512)

	log.Printf("[pcap-agg] RUN_ID=%s iface=%s promisc=%v snaplen=%d window=%dms bpf=%q",
		runID, iface, promisc, snaplen, windowMS, bpf)

	// Mongo connect
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	mc, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		log.Fatalf("Mongo connect error: %v", err)
	}
	defer func() {
		_ = mc.Disconnect(context.Background())
	}()
	coll := mc.Database(dbName).Collection(collName)

	// Open pcap
	handle, err := pcap.OpenLive(iface, int32(snaplen), promisc, pcap.BlockForever)
	if err != nil {
		log.Fatalf("pcap.OpenLive gagal: %v\nHint: jalankan CMD sebagai Administrator & cek nama interface", err)
	}
	defer handle.Close()

	// Apply BPF (opsional)
	if strings.TrimSpace(bpf) != "" {
		if err := handle.SetBPFFilter(bpf); err != nil {
			log.Fatalf("SetBPFFilter gagal untuk %q: %v", bpf, err)
		}
		log.Printf("BPF aktif: %s", bpf)
	}

	src := gopacket.NewPacketSource(handle, handle.LinkType())
	in := src.Packets()

	// Aggregation loop
	ticker := time.NewTicker(time.Duration(windowMS) * time.Millisecond)
	defer ticker.Stop()

	var agg windowAgg
	agg.reset(nowUTC().Truncate(time.Duration(windowMS) * time.Millisecond))

	// batching insert
	const batchWindows = 10 // flush setiap 10 window atau saat shutdown
	batch := make([]interface{}, 0, batchWindows)

	// signals
	sigc := make(chan os.Signal, 1)
	signal.Notify(sigc, os.Interrupt, syscall.SIGTERM)

	flush := func() {
		if len(batch) == 0 {
			return
		}
		ctxFlush, cancelFlush := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancelFlush()
		_, err := coll.InsertMany(ctxFlush, batch)
		if err != nil {
			log.Printf("WARN: InsertMany gagal (%d dok): %v. Akan coba insert satuan.", len(batch), err)
			for _, doc := range batch {
				_, _ = coll.InsertOne(context.Background(), doc) // best-effort
			}
		}
		log.Printf("Flush %d window → MongoDB", len(batch))
		batch = batch[:0]
	}

	makeDoc := func(w windowAgg) PcapStatDoc {
		return PcapStatDoc{
			TSMS:       w.start.UnixMilli(),
			WindowMS:   int32(windowMS),
			IFace:      ifaceLabel,
			Packets:    w.pkts,
			Bytes:      w.bytes,
			MQTTPkts:   w.mqttpk,
			RunID:      runID,
			InsertedAt: time.Now().UTC().UnixMilli(),
		}
	}

	log.Println("[pcap-agg] mulai capture & agregasi… (Ctrl+C untuk berhenti)")

loop:
	for {
		select {
		case <-sigc:
			log.Println("Signal diterima, akan shutdown…")
			// masukkan window berjalan
			doc := makeDoc(agg)
			batch = append(batch, docToBSON(doc))
			flush()
			break loop

		case pkt, ok := <-in:
			if !ok {
				log.Println("PacketSource ditutup (EOF).")
				break loop
			}
			// Akumulasi
			agg.pkts++
			agg.bytes += captureBytes(pkt)
			if isMQTTPacket(pkt) {
				agg.mqttpk++
			}

		case t := <-ticker.C:
			// Tutup window lama → push ke batch
			doc := makeDoc(agg)
			batch = append(batch, docToBSON(doc))

			// Flush per N window
			if len(batch) >= batchWindows {
				flush()
			}

			// Reset untuk window baru
			nextStart := t.UTC().Truncate(time.Duration(windowMS) * time.Millisecond)
			agg.reset(nextStart)
		}
	}

	log.Println("[pcap-agg] selesai.")
}

// docToBSON mengubah struct ke dokumen BSON (tanpa field kosong)
func docToBSON(d PcapStatDoc) bson.D {
	doc := bson.D{
		{"ts_ms", d.TSMS},
		{"window_ms", d.WindowMS},
		{"packets", d.Packets},
		{"bytes", d.Bytes},
		{"run_id", d.RunID},
		{"inserted_at_ms", d.InsertedAt},
	}
	if d.MQTTPkts > 0 {
		doc = append(doc, bson.E{Key: "mqtt_packets", Value: d.MQTTPkts})
	}
	if strings.TrimSpace(d.IFace) != "" {
		doc = append(doc, bson.E{Key: "iface", Value: d.IFace})
	}
	return doc
}
