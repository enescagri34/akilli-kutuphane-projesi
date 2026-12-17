/*
  SmartLibrary — Masa A-1 (desk_id = 1)
  ESP32 NodeMCU-32S + LD2410C OUT + DHT22 + LDR + ortak anot RGB LED.
  Telemetri: Wi-Fi uzerinden POST /api/desks/telemetry, 5 sn'de bir.
  LED durumu: POST ardindan GET /api/desks/1 ile backend'den okunur.
  secrets.h dosyasını secrets.example.h'den kopyalayıp kendiniz doldurun.
*/
#include <WiFi.h>
#include <WiFiClient.h>
#include <HTTPClient.h>
#include <DHT.h>
#include "secrets.h"

constexpr int RADAR_PIN = 33;
constexpr int DHT_PIN = 4;
constexpr int LDR_PIN = 34;
constexpr int RED_PIN = 25;
constexpr int GREEN_PIN = 26;
constexpr int BLUE_PIN = 27;

constexpr unsigned long RADAR_DEBOUNCE_MS = 2000;
constexpr unsigned long DHT_INTERVAL_MS = 2500;
constexpr unsigned long TELEMETRY_INTERVAL_MS = 5000;
constexpr unsigned long WIFI_RETRY_MS = 10000;
constexpr unsigned long STATUS_STALE_MS = 30000; // Uzun API kesintisinde masa bos gosterilmesin.

DHT dht(DHT_PIN, DHT22);

// LED: radar fiziksel varligi hizli gosterir; bos / gecici ayrilma
// kararini Go backend'deki masa durumundan aliriz.
enum class BackendStatus : uint8_t { Unknown, Empty, Occupied, Grace };
BackendStatus backendStatus = BackendStatus::Unknown;
unsigned long lastStatusSync = 0;

const char* statusName(BackendStatus status) {
  switch (status) {
    case BackendStatus::Empty: return "empty";
    case BackendStatus::Occupied: return "occupied";
    case BackendStatus::Grace: return "grace";
    default: return "unknown";
  }
}

bool deskOccupied = false;
bool rawPresence = false;
unsigned long rawChangedAt = 0;
unsigned long lastDhtRead = 0;
unsigned long lastTelemetry = 0;
unsigned long lastWiFiAttempt = 0;
float temperature = NAN;
float humidity = NAN;
int lightRaw = 0;

void updateLed() {
  // Ortak anot RGB: LOW = renk acik.
  // Bos masa: radar yok + backend empty => YESIL.
  // Yeni gelen kisi: radar var + backend empty => SARI (30 sn onay bekliyor).
  // Yalnizca backend'de kullanici + sensor onayli occupied => KIRMIZI.
  // Ayrilan kisi veya baglanti belirsizligi: => SARI (musait degil).
  const bool approvedPresence = deskOccupied &&
      (backendStatus == BackendStatus::Occupied);
  const bool confirmedEmpty = !deskOccupied && backendStatus == BackendStatus::Empty;
  const bool yellow = !approvedPresence && !confirmedEmpty;

  digitalWrite(RED_PIN, (approvedPresence || yellow) ? LOW : HIGH);
  digitalWrite(GREEN_PIN, (confirmedEmpty || yellow) ? LOW : HIGH);
  digitalWrite(BLUE_PIN, HIGH);
}

void readSensors(unsigned long now) {
  bool nextPresence = digitalRead(RADAR_PIN) == HIGH;
  if (nextPresence != rawPresence) {
    rawPresence = nextPresence;
    rawChangedAt = now;
  }

  if (rawPresence != deskOccupied && now - rawChangedAt >= RADAR_DEBOUNCE_MS) {
    deskOccupied = rawPresence;
    updateLed();
    Serial.println(deskOccupied ? "RADAR: VAR (LED API ONAYINA GORE)" : "RADAR: YOK (LED API DURUMUNA GORE)");
  }

  if (now - lastDhtRead >= DHT_INTERVAL_MS) {
    lastDhtRead = now;
    // Hatalı DHT okumasını JSON'a eklemeyiz; backend eski değeri korur.
    temperature = dht.readTemperature();
    humidity = dht.readHumidity();
    lightRaw = analogRead(LDR_PIN);

    Serial.printf("Durum=%s | Sicaklik=%.1f | Nem=%.1f | Isik ADC=%d\n",
                  deskOccupied ? "DOLU" : "BOS", temperature, humidity, lightRaw);
  }
}

String telemetryJson() {
  String body;
  body.reserve(128);
  body += "{\"desk_id\":1,\"presence\":";
  body += deskOccupied ? "true" : "false";
  if (isfinite(temperature)) {
    body += ",\"temperature\":";
    body += String(temperature, 1);
  }
  if (isfinite(humidity)) {
    body += ",\"humidity\":";
    body += String(humidity, 1);
  }
  body += ",\"light_raw\":";
  body += String(lightRaw);
  body += "}";
  return body;
}

// GET /api/desks/1 JSON'undan "display_status" alanini okur.
// Bu alan kullanici check-in onayini da icerir: pending/offline -> sari.
// Kendi Go backend'imizin sabit JSON semasini kullanir; ek kutuphane gerekmez.
bool parseBackendStatus(const String& json, BackendStatus& result) {
  const int key = json.indexOf("\"display_status\"");
  if (key < 0) return false;
  const int colon = json.indexOf(':', key + 8);
  if (colon < 0) return false;
  const int firstQuote = json.indexOf('"', colon + 1);
  if (firstQuote < 0) return false;
  const int lastQuote = json.indexOf('"', firstQuote + 1);
  if (lastQuote < 0) return false;

  const String status = json.substring(firstQuote + 1, lastQuote);
  if (status == "empty") result = BackendStatus::Empty;
  else if (status == "occupied") result = BackendStatus::Occupied;
  else if (status == "grace" || status == "pending") result = BackendStatus::Grace;
  else if (status == "offline") result = BackendStatus::Unknown;
  else return false;
  return true;
}

// Mevcut TELEMETRY_URL uzerinden masa detay URL'si turetilir.
// secrets.h'ye yeni ayar eklemeye gerek yoktur.
void syncBackendStatus() {
  const String telemetryPath = "/api/desks/telemetry";
  String url = TELEMETRY_URL;
  if (!url.endsWith(telemetryPath)) {
    Serial.println("HATA: TELEMETRY_URL /api/desks/telemetry ile bitmeli");
    return;
  }
  url.remove(url.length() - telemetryPath.length());
  url += "/api/desks/1";

  WiFiClient client;
  HTTPClient http;
  if (!http.begin(client, url)) {
    Serial.println("HATA: Masa durum URL gecersiz");
    return;
  }
  http.setTimeout(3000);
  const int code = http.GET();
  if (code == HTTP_CODE_OK) {
    BackendStatus next;
    if (parseBackendStatus(http.getString(), next)) {
      if (backendStatus != next) {
        Serial.print("Backend masa durumu: ");
        Serial.println(statusName(next));
      }
      backendStatus = next;
      lastStatusSync = millis();
      updateLed();
    } else {
      Serial.println("HATA: API JSON'unda gecerli display_status yok");
    }
  } else {
    Serial.printf("GET /api/desks/1 -> HTTP %d\n", code);
  }
  http.end();
}

bool sendTelemetry() {
  if (WiFi.status() != WL_CONNECTED) {
    Serial.println("Telemetri bekliyor: Wi-Fi bagli degil");
    return false;
  }

  WiFiClient client;
  HTTPClient http;
  if (!http.begin(client, TELEMETRY_URL)) {
    Serial.println("HATA: Telemetri URL gecersiz");
    return false;
  }
  http.setTimeout(3000);
  http.addHeader("Content-Type", "application/json");
  if (DEVICE_API_KEY[0] != '\0') {
    http.addHeader("X-Device-Key", DEVICE_API_KEY);
  }

  String body = telemetryJson();
  int code = http.POST(body);
  Serial.print("POST /api/desks/telemetry -> HTTP ");
  Serial.println(code);
  if (code != 204) {
    Serial.println(http.getString());
  }
  http.end();
  return code == HTTP_CODE_NO_CONTENT;
}

void setup() {
  Serial.begin(115200);
  pinMode(RADAR_PIN, INPUT);
  pinMode(RED_PIN, OUTPUT);
  pinMode(GREEN_PIN, OUTPUT);
  pinMode(BLUE_PIN, OUTPUT);
  digitalWrite(RED_PIN, HIGH);
  digitalWrite(GREEN_PIN, HIGH);
  digitalWrite(BLUE_PIN, HIGH);

  dht.begin();
  analogReadResolution(12); // GPIO34 ADC1: Wi-Fi ile birlikte kullanılabilir.

  delay(2000);
  rawPresence = digitalRead(RADAR_PIN) == HIGH;
  deskOccupied = rawPresence;
  rawChangedAt = millis();
  updateLed();

  WiFi.mode(WIFI_STA);
  WiFi.begin(WIFI_SSID, WIFI_PASSWORD);
  lastWiFiAttempt = millis();
  lastTelemetry = millis();

  Serial.println("SmartLibrary A-1 baslatildi");
}

void loop() {
  const unsigned long now = millis();
  readSensors(now);

  if (WiFi.status() != WL_CONNECTED && now - lastWiFiAttempt >= WIFI_RETRY_MS) {
    lastWiFiAttempt = now;
    WiFi.disconnect();
    WiFi.begin(WIFI_SSID, WIFI_PASSWORD);
    Serial.println("Wi-Fi yeniden baglanmaya calisiliyor...");
  }

  // Server durumu 30 sn'dir dogrulanamiyorsa yanlis yesil yakmayalim.
  if (backendStatus != BackendStatus::Unknown &&
      now - lastStatusSync >= STATUS_STALE_MS) {
    backendStatus = BackendStatus::Unknown;
    updateLed();
    Serial.println("Backend durum bilgisi eski: LED guvenli modda");
  }

  if (now - lastTelemetry >= TELEMETRY_INTERVAL_MS) {
    lastTelemetry = now;
    // POST basariliysa ayni backend'den durum al ve LED'i guncelle.
    if (sendTelemetry()) {
      syncBackendStatus();
    }
  }

  delay(50);
}
