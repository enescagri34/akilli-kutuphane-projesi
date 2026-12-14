#pragma once

// Arduino IDE: bu dosyayi "secrets.h" olarak kopyalayin ve duzenleyin.
// secrets.h Git'e eklenmez.
constexpr char WIFI_SSID[] = "2.4GHz_WIFI_ADI";
constexpr char WIFI_PASSWORD[] = "WIFI_SIFRESI";

// Bilgisayarin LAN IPv4 adresi; ESP32'nin kendi IP adresi DEGIL.
// Ornek: http://192.168.1.100:8080/api/desks/telemetry
constexpr char TELEMETRY_URL[] = "http://192.168.1.100:8080/api/desks/telemetry";

// BACKEND/.env dosyasinda DEVICE_API_KEY doluysa ayni anahtari buraya girin.
constexpr char DEVICE_API_KEY[] = "";
