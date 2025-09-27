/*
 * ESP32 Publisher — Baseline MQTT (QoS0/1) + optional Echo
 * - Kompatibel Arduino-ESP32 core v2.x (event Wi-Fi baru)
 * - AsyncMqttClient + AsyncTCP + ArduinoJson
 * - ONE_WAY: field "ts" (epoch ms, UTC via NTP)
 * - Echo opsional: publish <ns>/echo/req setiap ECHO_EVERY_N pesan
 *
 * Konfigurasi: edit bagian "USER CONFIG" di bawah.
 */

#include <WiFi.h>
#include <AsyncMqttClient.h>
#include <ArduinoJson.h>
#include <Ticker.h>
#include <time.h>
#include <sys/time.h>

// =====================
// USER CONFIG (EDIT)
// =====================
const char* WIFI_SSID   = "HUAWEI-2.4G-4Bdx";
const char* WIFI_PASS   = "ckuDv79Z";

const char* MQTT_HOST   = "192.168.100.18";
const uint16_t MQTT_PORT = 1883;

const char* TOPIC_NAMESPACE = "unram/iot/lab1"; // mis. unram/iot/lab1
const char* DEVICE_ID       = "esp32-1";        // id perangkat
const uint8_t PUB_QOS       = 0;                // 0 atau 1
const uint32_t INTERVAL_MS  = 1000;             // interval publish data
const size_t  PAYLOAD_BYTES = 80;               // target ukuran payload
const uint32_t ECHO_EVERY_N = 0;                // 0=off; >0: kirim echo tiap N pesan

// NTP (pakai UTC untuk konsistensi dengan logger)
const char* NTP_SERVER      = "pool.ntp.org";
const long  GMT_OFFSET_SEC  = 0;
const int   DST_OFFSET_SEC  = 0;

// =====================
// Globals
// =====================
AsyncMqttClient mqttClient;
Ticker wifiReconnectTimer;
Ticker mqttReconnectTimer;

volatile bool wifiConnected = false;
uint64_t seq = 0;
uint64_t echoSeq = 0;

String dataTopic;
String echoReqTopic;

// loop scheduler
uint32_t lastPublishMs = 0;

// =====================
// Utils
// =====================
uint64_t nowEpochMs() {
  struct timeval tv;
  gettimeofday(&tv, nullptr);
  return (uint64_t)tv.tv_sec * 1000ULL + (uint64_t)(tv.tv_usec / 1000ULL);
}

// Tambah field "pad" agar ukuran JSON ~ targetBytes (perkiraan)
void padJsonToSize(JsonDocument& doc, size_t targetBytes) {
  if (targetBytes == 0) return;
  size_t currentSize = measureJson(doc);
  if (currentSize >= targetBytes) return;
  size_t padLen = (targetBytes > currentSize + 20) ? (targetBytes - currentSize - 20) : 0;
  if (padLen > 0) {
    String padStr; padStr.reserve(padLen);
    for (size_t i = 0; i < padLen; i++) padStr += 'x';
    doc["pad"] = padStr;
  }
}

// =====================
// Wi-Fi
// =====================
void connectToWifi() {
  WiFi.mode(WIFI_STA);
  WiFi.begin(WIFI_SSID, WIFI_PASS);
}

// Handler untuk Arduino-ESP32 core v2.x
// (pakai beberapa case agar kompatibel lintas versi)
void onWifiEvent(arduino_event_id_t event, WiFiEventInfo_t info) {
  switch (event) {

    // got IP
    #ifdef ARDUINO_EVENT_WIFI_STA_GOT_IP
    case ARDUINO_EVENT_WIFI_STA_GOT_IP:
    #endif
    #ifdef IP_EVENT_STA_GOT_IP
    case IP_EVENT_STA_GOT_IP:
    #endif
    {
      wifiConnected = true;
      // setup NTP sekali saat dapat IP
      configTime(GMT_OFFSET_SEC, DST_OFFSET_SEC, NTP_SERVER);
      mqttClient.connect();
      break;
    }

    // disconnected
    #ifdef ARDUINO_EVENT_WIFI_STA_DISCONNECTED
    case ARDUINO_EVENT_WIFI_STA_DISCONNECTED:
    #endif
    #ifdef WIFI_EVENT_STA_DISCONNECTED
    case WIFI_EVENT_STA_DISCONNECTED:
    #endif
    {
      wifiConnected = false;
      mqttReconnectTimer.detach();
      wifiReconnectTimer.once_ms(2000, connectToWifi);
      break;
    }

    default:
      break;
  }
}

// =====================
// MQTT
// =====================
void connectToMqtt() {
  if (wifiConnected) mqttClient.connect();
}

void scheduleMqttReconnect() {
  mqttReconnectTimer.once_ms(2000, connectToMqtt);
}

void onMqttConnect(bool sessionPresent) {
  // tidak perlu apa-apa di sini; publish dijadwalkan via loop()
}

void onMqttDisconnect(AsyncMqttClientDisconnectReason reason) {
  if (wifiConnected) scheduleMqttReconnect();
}

void publishDataAndMaybeEcho() {
  // payload data
  StaticJsonDocument<256> doc;
  doc["id"] = DEVICE_ID;
  doc["seq"] = (uint64_t)seq++;
  doc["ts"]  = nowEpochMs();      // UTC epoch ms
  doc["v"]   = (int)random(0, 1000);

  JsonObject meta = doc.createNestedObject("meta");
  meta["qos"]  = PUB_QOS;
  meta["size"] = PAYLOAD_BYTES;

  padJsonToSize(doc, PAYLOAD_BYTES);

  char buf[512];
  size_t n = serializeJson(doc, buf, sizeof(buf));
  mqttClient.publish(dataTopic.c_str(), PUB_QOS, false, (const char*)buf, n);

  // echo opsional
  if (ECHO_EVERY_N > 0 && (seq % ECHO_EVERY_N) == 0) {
    StaticJsonDocument<256> e;
    e["id"]  = DEVICE_ID;
    e["seq"] = (uint64_t)echoSeq++;
    e["ts"]  = nowEpochMs(); // t0 untuk RTT
    JsonObject m = e.createNestedObject("meta");
    m["qos"]  = PUB_QOS;
    m["size"] = PAYLOAD_BYTES;
    padJsonToSize(e, PAYLOAD_BYTES);

    char ebuf[512];
    size_t en = serializeJson(e, ebuf, sizeof(ebuf));
    mqttClient.publish(echoReqTopic.c_str(), PUB_QOS, false, (const char*)ebuf, en);
  }
}

// =====================
// Setup / Loop
// =====================
void setup() {
  Serial.begin(115200);
  delay(200);

  dataTopic    = String(TOPIC_NAMESPACE) + "/data/" + DEVICE_ID;
  echoReqTopic = String(TOPIC_NAMESPACE) + "/echo/req";

  // Wi-Fi event & connect
  WiFi.onEvent(onWifiEvent);
  connectToWifi();

  // MQTT config
  mqttClient.setServer(MQTT_HOST, MQTT_PORT);
  String cid = String(DEVICE_ID) + "-" + String((uint32_t)ESP.getEfuseMac(), HEX);
  mqttClient.setClientId(cid.c_str());
  mqttClient.onConnect(onMqttConnect);
  mqttClient.onDisconnect(onMqttDisconnect);
  mqttClient.setKeepAlive(30);

  randomSeed(esp_timer_get_time());

  lastPublishMs = millis();
}

void loop() {
  // scheduler publish non-ISR
  uint32_t now = millis();
  if ((now - lastPublishMs) >= INTERVAL_MS) {
    lastPublishMs = now;
    if (wifiConnected && mqttClient.connected()) {
      publishDataAndMaybeEcho();
    }
  }
}
