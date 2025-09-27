package main

import (
	"log"
	"os"
	"strconv"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/joho/godotenv"
)

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" { return v }
	return def
}
func getenvInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil { return i }
	}
	return def
}

func main() {
	_ = godotenv.Load()
	host := os.Getenv("MQTT_BROKER_HOST")
	port := getenvInt("MQTT_BROKER_PORT", 1883)
	ns := os.Getenv("TOPIC_NAMESPACE")
	if host == "" || ns == "" {
		log.Fatal("ENV MQTT_BROKER_HOST dan TOPIC_NAMESPACE wajib diisi")
	}
	subQoS := byte(getenvInt("SUB_QOS", 0))
	pubQoS := byte(getenvInt("PUB_QOS", 0))
	req := ns + "/echo/req"
	resp := ns + "/echo/resp"

	opts := mqtt.NewClientOptions().
		AddBroker("tcp://" + host + ":" + strconv.Itoa(port)).
		SetClientID("echo-" + strconv.FormatInt(time.Now().UnixNano(), 36)).
		SetKeepAlive(30 * time.Second).
		SetAutoReconnect(true).
		SetConnectRetry(true)
	client := mqtt.NewClient(opts)
	if tok := client.Connect(); tok.Wait() && tok.Error() != nil {
		log.Fatalf("MQTT connect error: %v", tok.Error())
	}
	defer client.Disconnect(250)
	log.Printf("echo-go subscribed: %s → will publish to %s", req, resp)

	if tok := client.Subscribe(req, subQoS, func(c mqtt.Client, m mqtt.Message) {
		c.Publish(resp, pubQoS, false, m.Payload())
	}); tok.Wait() && tok.Error() != nil {
		log.Fatalf("subscribe error: %v", tok.Error())
	}

	select {} // run forever
}
