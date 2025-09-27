package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/process"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// ---------- ENV helpers ----------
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

// ---------- Doc type ----------
type BrokerSysDoc struct {
	TSMS        int64   `bson:"ts_ms"`
	CPUPct      float64 `bson:"cpu_pct"`
	MemMB       float64 `bson:"mem_mb"`
	HostCPUPct  *float64 `bson:"host_cpu_pct,omitempty"`
	HostMemMB   *float64 `bson:"host_mem_mb,omitempty"`
	RunID       string  `bson:"run_id"`
	InsertedAt  int64   `bson:"inserted_at_ms"`
}

// ---------- Process discovery ----------
func findProcessByName(ctx context.Context, name string) (*process.Process, error) {
	name = strings.ToLower(name)
	procs, err := process.ProcessesWithContext(ctx)
	if err != nil {
		return nil, err
	}
	for _, p := range procs {
		n, err := p.NameWithContext(ctx)
		if err != nil {
			continue
		}
		if strings.ToLower(n) == name {
			return p, nil
		}
	}
	return nil, errors.New("process not found: " + name)
}

// ---------- Helpers ----------
func bytesToMB(b uint64) float64 {
	return float64(b) / (1024.0 * 1024.0)
}

func nowMS() int64 { return time.Now().UTC().UnixMilli() }

// ---------- Main ----------
func main() {
	_ = godotenv.Load()

	runID := os.Getenv("RUN_ID")
	if runID == "" {
		log.Fatal("ENV RUN_ID wajib diisi")
	}
	mongoURI := getenv("MONGO_URI", "mongodb://127.0.0.1:27017")
	dbName := getenv("MONGO_DB_NAME", "iot_perf_unram")
	collName := getenv("COLL_BROKER", "broker_sys")
	intervalMS := getenvInt("SAMPLE_INTERVAL_MS", 1000)
	if intervalMS <= 0 {
		log.Fatal("SAMPLE_INTERVAL_MS harus > 0")
	}
	procName := getenv("PROC_NAME", "mosquitto.exe")
	includeHost := getenvBool("INCLUDE_HOST_METRICS", false)
	batchSamples := getenvInt("BATCH_SAMPLES", 10)
	if batchSamples < 1 {
		batchSamples = 1
	}

	log.Printf("[collector] RUN_ID=%s proc=%s interval=%dms includeHost=%v batch=%d",
		runID, procName, intervalMS, includeHost, batchSamples)

	// Mongo connect
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	mc, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		log.Fatalf("Mongo connect error: %v", err)
	}
	defer func() { _ = mc.Disconnect(context.Background()) }()
	coll := mc.Database(dbName).Collection(collName)

	// Resolve process (with retry loop in background)
	resCtx := context.Background()
	var proc *process.Process
	resolve := func() {
		p, err := findProcessByName(resCtx, procName)
		if err != nil {
			log.Printf("WARN: %v (akan retry tiap 2s)", err)
			proc = nil
			return
		}
		proc = p
		// prime CPU measurement: first call often returns 0
		_, _ = proc.CPUPercentWithContext(resCtx)
		log.Printf("OK: menemukan proses %s (pid=%d)", procName, proc.Pid)
	}
	resolve() // initial try

	// signals
	sigc := make(chan os.Signal, 1)
	signal.Notify(sigc, os.Interrupt, syscall.SIGTERM)

	// ticker
	ticker := time.NewTicker(time.Duration(intervalMS) * time.Millisecond)
	defer ticker.Stop()

	type batchItem = interface{}
	batch := make([]batchItem, 0, batchSamples)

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
		log.Printf("Flush %d sampel → MongoDB", len(batch))
		batch = batch[:0]
	}

	log.Println("[collector] mulai sampling… (Ctrl+C untuk berhenti)")

loop:
	for {
		select {
		case <-sigc:
			log.Println("Signal diterima, akan shutdown…")
			flush()
			break loop

		case <-ticker.C:
			// if process not found, retry resolve
			if proc == nil {
				resolve()
				if proc == nil {
					// still not found, skip this tick
					continue
				}
			}

			// Guard: process may exit between ticks
			exists, err := proc.IsRunning()
			if err != nil || !exists {
				log.Printf("WARN: proses %s tidak berjalan, akan di-resolve ulang…", procName)
				proc = nil
				continue
			}

			// CPU percent (per process)
			cpuPct, err := proc.CPUPercentWithContext(resCtx)
			if err != nil {
				log.Printf("WARN: CPUPercent error: %v", err)
				// try re-resolve next tick
				proc = nil
				continue
			}

			// Memory (RSS)
			minfo, err := proc.MemoryInfoWithContext(resCtx)
			if err != nil {
				log.Printf("WARN: MemoryInfo error: %v", err)
				proc = nil
				continue
			}

			var hostCPU *float64
			var hostMem *float64
			if includeHost {
				// host CPU% since last call (instant). On Windows, use interval=0 for non-blocking.
				percent, err := cpu.Percent(0, false)
				if err == nil && len(percent) > 0 {
					v := percent[0]
					hostCPU = &v
				}
				if vm, err := mem.VirtualMemory(); err == nil {
					v := float64(vm.Used) / (1024.0 * 1024.0)
					hostMem = &v
				}
			}

			doc := bson.D{
				{"ts_ms", nowMS()},
				{"cpu_pct", round2(cpuPct)},
				{"mem_mb", round2(bytesToMB(minfo.RSS))},
				{"run_id", runID},
				{"inserted_at_ms", nowMS()},
			}
			if hostCPU != nil {
				doc = append(doc, bson.E{Key: "host_cpu_pct", Value: round2(*hostCPU)})
			}
			if hostMem != nil {
				doc = append(doc, bson.E{Key: "host_mem_mb", Value: round2(*hostMem)})
			}
			batch = append(batch, doc)

			if len(batch) >= batchSamples {
				flush()
			}
		}
	}

	log.Println("[collector] selesai.")
	if runtime.GOOS == "windows" {
		// small delay to ensure logs flush on Windows console
		time.Sleep(200 * time.Millisecond)
	}
}

// round2 membulatkan ke 2 decimal places (untuk CPU/mem yang rapi)
func round2(v float64) float64 {
	return float64(int(v*100+0.5)) / 100.0
}
