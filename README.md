# Thor'un Scraper'ı (Tor SOCKS5 Web Scraper)

Bu proje, `targets.yaml` dosyasındaki hedef URL'lere **Tor üzerinden (SOCKS5)** istek atar.
Başarılı (2xx) yanıtların HTML içeriğini `output/html/` altına kaydeder ve tarama raporlarını `output/logs/` altında üretir.

## Gereksinimler
- Tor Browser (çalışır durumda, CONNECT edilmiş)
- Go (Golang)

## Kurulum
Projeyi klasöre aldıktan sonra:

## Çalıştırma

Tor Browser açık ve bağlıyken:

go run main.go -in targets.yaml -socks 127.0.0.1:9150


```bash
go mod init thor-scraper
go get golang.org/x/net/proxy



## 1. Amaç
Bu çalışmanın amacı, `targets.yaml` dosyasında listelenen hedef URL’lere **Tor ağı üzerinden (SOCKS5 proxy)** erişim sağlayarak:
- hedeflerin erişilebilirliğini test etmek,
- başarılı yanıtların HTML içeriğini kaydetmek,
- tüm sonuçları log ve JSON formatında raporlamaktır.

## 2. Yöntem
Uygulama Go dili ile geliştirilmiştir. Ağ trafiği doğrudan internete çıkmadan, Tor Browser’ın sağladığı SOCKS5 proxy üzerinden yönlendirilmiştir.

- Proxy: `127.0.0.1:9150` (Tor Browser)
- İstek tipi: HTTP GET
- Başarı kriteri: HTTP 2xx
- Başarılı hedeflerde çıktı: `output/html/*.html`
- Hata durumunda: Program durmadan sıradaki hedefe geçer.

## 3. Tor Doğrulaması
Tor üzerinden çıkış yapıldığını doğrulamak için `https://check.torproject.org/api/ip` endpoint’i kullanılmıştır.
Çalıştırma sırasında:
- `is_tor=true`
sonucu alınmış ve `output/logs/scan_meta.json` dosyasına kaydedilmiştir.


Başarılı hedeflerin HTML çıktıları `output/html/` altında oluşturulmuştur.
Başarısız hedefte alınan hata, onion servisinin geçici olarak erişilememesi veya Tor tarafındaki bağlantı hataları ile ilişkilidir.

## 4. Üretilen Dosyalar
- `output/logs/scan_report.log`
- `output/logs/scan_report.json`
- `output/logs/scan_meta.json`
- `output/html/*.html`

