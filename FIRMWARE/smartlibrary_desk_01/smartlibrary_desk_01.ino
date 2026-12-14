/*
  SmartLibrary — Masa A-1 (desk_id = 1)
  ESP32 NodeMCU-32S + LD2410C OUT + DHT22 + LDR + ortak anot RGB LED.
  Telemetri: Wi-Fi üzerinden POST /api/desks/telemetry, 5 sn'de bir.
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

DHT dht(DHT_PIN, DHT22);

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
  // Ortak anot: LOW yanar, HIGH soner.
  digitalWrite(RED_PIN, deskOccupied ? LOW : HIGH);
  digitalWrite(GREEN_PIN, deskOccupied ? HIGH : LOW);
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
    Serial.println(deskOccupied ? "MASA DOLU - KIRMIZI" : "MASA BOS - YESIL");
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

void sendTelemetry() {
  if (WiFi.status() != WL_CONNECTED) {
    Serial.println("Telemetri bekliyor: Wi-Fi bagli degil");
    return;
  }

  WiFiClient client;
  HTTPClient http;
  if (!http.begin(client, TELEMETRY_URL)) {
    Serial.println("HATA: Telemetri URL gecersiz");
    return;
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

  if (now - lastTelemetry >= TELEMETRY_INTERVAL_MS) {
    lastTelemetry = now;
    sendTelemetry();
  }

  delay(50);
}
