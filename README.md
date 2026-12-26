# EasyTcp

[English](#english) · [Türkçe](#türkçe) · [Developer guide](https://hackpatato.github.io/EasyTcpLib/) · [Türkçe kılavuz](https://hackpatato.github.io/EasyTcpLib/tr.html) · [Apache License 2.0](LICENSE)

## English

EasyTcp is a Go library for TCP connections over TLS 1.3. Use a standard `net.Conn` for byte streams or `Send` and `Receive` to exchange complete messages.

**Prototype.** The client verifies the server. Your app handles user authentication. Independent security review is pending, so keep it out of production.

### Quick start

[Make your first connection →](https://hackpatato.github.io/EasyTcpLib/index.html#deneme)

Try the [two-terminal demo](#demo) from the repository root on Linux. You’ll need Go 1.27, cgo, a C compiler, pkg-config and OpenSSL development files supporting `SecP384r1MLKEM1024`.

The setup builds the examples and creates a one-day certificate in a temporary directory. Run the printed `cd` command in terminal 2. Keep `key.pem` private.

## Türkçe

EasyTcp, Go uygulamalarında TLS 1.3 üzerinden TCP bağlantısı kurmanı sağlar. Bayt akışı için `net.Conn`, mesajları tek parça hâlinde gönderip almak için `Send` ve `Receive` kullanabilirsin.

**Prototip.** İstemci sunucunun kimliğini doğrular. Kullanıcıları doğrulamak uygulamanın sorumluluğunda. Bağımsız güvenlik incelemesi tamamlanana kadar üretimde kullanma.

### Yerel deneme

[İlk bağlantını kur →](https://hackpatato.github.io/EasyTcpLib/tr.html#deneme)

Linux’ta iki terminal aç. İlk terminalde depo köküne geç. Go 1.27, cgo, C derleyicisi, pkg-config ve `SecP384r1MLKEM1024` destekli OpenSSL geliştirme dosyaları gerekiyor.

Aşağıdaki komutlar örnekleri derler ve geçici bir dizinde bir günlük sertifika oluşturur. Ekrana yazılan `cd` komutunu ikinci terminalde çalıştır. `key.pem` dosyasını kimseyle paylaşma.

## Demo

**Terminal 1 · Bash**

```sh
demo=$(mktemp -d) &&
openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:P-256 -noenc \
  -subj /CN=localhost -addext 'subjectAltName=IP:127.0.0.1' -days 1 \
  -keyout "$demo/key.pem" -out "$demo/cert.pem" &&
go build -buildvcs=false -o "$demo/" ./examples/... &&
printf 'cd "%s"\n' "$demo" &&
cd "$demo"
```

Pick a row and start terminal 1 first. / Bir satır seç ve önce ilk terminaldeki komutu çalıştır.

| Example · Örnek | Terminal 1 | Terminal 2 | Result · Sonuç |
| --- | --- | --- | --- |
| [Calculator · Hesap makinesi](examples/calculator/main.go) | `./calculator -server` | `./calculator 6 '*' 7` | `OK 42` |
| [P2P chat · Sohbet](examples/chat/main.go) | `./chat -listen` | `./chat` | Enter ↵ · `/quit` |
| [TCP echo · Ham akış](examples/server/main.go) | `./server` | [`./client`](examples/client/main.go) | `Merhaba EasyTcp!` |
| [Ping · Mesaj](examples/messages/main.go) | `./messages -server` | `./messages` | `Merhaba EasyTcp!` |

Stop the server with Ctrl+C before switching examples. / Örnek değiştirirken çalışan sunucuyu Ctrl+C ile durdur.

---

[Tests · Testler](TESTING.md) · [Results · Sonuçlar](REPORT.md) · [Contributing · Katkı](AGENTS.md)

Developed with AI assistance. / Yapay zekâ desteğiyle geliştirildi.
