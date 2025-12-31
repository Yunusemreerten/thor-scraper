# Thor'un Scraper'ý (Tor SOCKS5 Web Scraper)

Bu proje, `targets.yaml` dosyasýndaki hedef URL'lere **Tor üzerinden (SOCKS5)** istek atar.
Baþarýlý (2xx) yanýtlarýn HTML içeriðini `output/html/` altýna kaydeder ve tarama raporlarýný `output/logs/` altýnda üretir.

## Gereksinimler
- Tor Browser (çalýþýr durumda, CONNECT edilmiþ)
- Go (Golang)

## Kurulum
Projeyi klasöre aldýktan sonra:

```bash
go mod init thor-scraper
go get golang.org/x/net/proxy



## 1. Amaç
Bu çalýþmanýn amacý, `targets.yaml` dosyasýnda listelenen hedef URL’lere **Tor aðý üzerinden (SOCKS5 proxy)** eriþim saðlayarak:
- hedeflerin eriþilebilirliðini test etmek,
- baþarýlý yanýtlarýn HTML içeriðini kaydetmek,
- tüm sonuçlarý log ve JSON formatýnda raporlamaktýr.

## 2. Yöntem
Uygulama Go dili ile geliþtirilmiþtir. Að trafiði doðrudan internete çýkmadan, Tor Browser’ýn saðladýðý SOCKS5 proxy üzerinden yönlendirilmiþtir.

- Proxy: `127.0.0.1:9150` (Tor Browser)
- Ýstek tipi: HTTP GET
- Baþarý kriteri: HTTP 2xx
- Baþarýlý hedeflerde çýktý: `output/html/*.html`
- Hata durumunda: Program durmadan sýradaki hedefe geçer.

## 3. Tor Doðrulamasý
Tor üzerinden çýkýþ yapýldýðýný doðrulamak için `https://check.torproject.org/api/ip` endpoint’i kullanýlmýþtýr.
Çalýþtýrma sýrasýnda:
- `is_tor=true`
sonucu alýnmýþ ve `output/logs/scan_meta.json` dosyasýna kaydedilmiþtir.



Baþarýlý hedeflerin HTML çýktýlarý `output/html/` altýnda oluþturulmuþtur.
Baþarýsýz hedefte alýnan hata, onion servisinin geçici olarak eriþilememesi veya Tor tarafýndaki baðlantý hatalarý ile iliþkilidir.

## 5. Üretilen Dosyalar
- `output/logs/scan_report.log`
- `output/logs/scan_report.json`
- `output/logs/scan_meta.json`
- `output/html/*.html`

