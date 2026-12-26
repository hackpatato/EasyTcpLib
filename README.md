# EaysTcp

[English](#english) · [Türkçe](#türkçe) · [Developer guide](https://hackpatato.github.io/EaysTcpLib/) · [Türkçe kılavuz](https://hackpatato.github.io/EaysTcpLib/tr.html)

## English

EaysTcp gives Go programs a TLS-protected TCP stream or a connection that sends complete messages. Try a two-person terminal chat or send an expression to a calculator over TCP.

EaysTcp was developed with AI assistance for coding, testing and documentation.

**Experimental.** Use test data in a controlled environment. Independent review is pending. Do not deploy in production. The client verifies the server. Your application must authenticate users and enforce access rules. A server that terminates TLS can read messages.

The guide works offline. Open [docs/index.html](docs/index.html) in a browser for the full API, annotated steps, source files and troubleshooting. Search with Ctrl+K or ⌘K. Select a result with the arrow keys and Enter. The online links above require GitHub Pages to serve the repository’s `docs` directory.

### Quick start

Use Linux with Bash, Go 1.27, cgo enabled, a C compiler, pkg-config and OpenSSL development files supporting `SecP384r1MLKEM1024`. Both client and server builds need OpenSSL. Local checks used Go 1.27.5 and OpenSSL 4.1.1.

From the repository root in terminal 1, build the examples and generate a one-day certificate for loopback. Stop if a command fails. Keep `key.pem` private and outside the repository.

```sh
go env CGO_ENABLED
pkg-config --modversion openssl
openssl list -tls-groups | grep SecP384r1MLKEM1024
demo=$(mktemp -d)
openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:P-256 -noenc \
  -subj /CN=localhost -addext 'subjectAltName=IP:127.0.0.1' -days 1 \
  -keyout "$demo/key.pem" -out "$demo/cert.pem"
go build -buildvcs=false -o "$demo/" ./examples/...
printf 'cd "%s"\n' "$demo"
cd "$demo"
```

Run the printed `cd` command in terminal 2. Start the left command first in each row. Both terminals stay in the temporary directory.

| Tutorial | Terminal 1 | Terminal 2 | What to expect |
| --- | --- | --- | --- |
| [Stream server](examples/server/main.go) and [client](examples/client/main.go) | `./server` | `./client` | Prints `Merhaba EaysTcp!`. Stop the server with Ctrl+C before the next row. |
| [Frames and ping](examples/messages/main.go) | `./messages -server` | `./messages` | Checks PONG, echoes the message and exits on both ends. |
| [Direct chat](examples/chat/main.go) | `./chat -listen` | `./chat` | Type on either side. Press Enter to send. Type `/quit` to exit. |
| [Calculator](examples/calculator/main.go) | `./calculator -server` | `./calculator 6 '*' 7` | The server returns `OK 42`. Stop it with Ctrl+C after trying the commands below. |

**Direct chat.** One peer accepts one TCP connection on `127.0.0.1:8444`. The other verifies its certificate using [demo.Dial](examples/internal/demo/client.go). No relay or automatic discovery is involved. Both sides can read and write concurrently. A line is limited to 4,096 bytes. An empty frame ends the chat. A pending read times out after five minutes. To use two machines on a private test network, see the [LAN instructions](docs/index.html#chat). The listener cannot identify the connecting peer.

**Calculator.** The client sends a space-separated expression to `127.0.0.1:8445`. The server handles one request per connection, sequentially. It checks the operator and operands and returns `OK` or `ERR`. Use a decimal point, quote the wildcard and use `--` before a negative first number. Floating-point rounding applies.

```sh
./calculator 8 + 4       # OK 12
./calculator -- -3 - 5   # OK -8
./calculator 6 '*' 7     # OK 42
./calculator 7 / 2       # OK 3.5
./calculator 1 / 0       # ERR division by zero
```

### Use the package

After publication, run `go get github.com/hackpatato/EaysTcpLib` in your own Go module. Import `"github.com/hackpatato/EaysTcpLib"` and use the package name `eaystcp`. This function assumes a trusted server certificate and a server using message mode.

```go
func exchange(ctx context.Context, addr string, body []byte) ([]byte, error) {
    client := eaystcp.Client{}
    m, err := client.DialMessages(ctx, addr, eaystcp.MessageConfig{})
    if err != nil {
        return nil, err
    }
    defer m.Close()
    if err := m.Send(body); err != nil {
        return nil, err
    }
    return m.Receive()
}
```

| Call | Purpose |
| --- | --- |
| `eaystcp.Listen`, `Server.Listen` | Load the PEM certificate and key. Use Server to override resource limits. |
| `Listener.Addr`, `Listener.Accept` | Find the bound address and accept a TLS stream as a `net.Conn`. Set read and write deadlines after connecting. |
| `eaystcp.DialContext`, `Client.DialContext` | Verify the server chain and target name. A non-nil Client.Roots replaces system trust. |
| `Listener.AcceptMessages`, `Client.DialMessages` | Select message framing on both ends. There is no automatic mode switching. |
| `MessageConn.Send`, `Receive`, `Ping`, `Close` | Send a frame, receive a complete payload, check liveness or release the stream. |
| `Listener.Stats`, `eaystcp.OpenSSLVersion` | Read resource and failure counters and the loaded OpenSSL version. |
| `Listener.Close`, `Listener.Shutdown` | Stop accepting while preserving delivered streams, or wait for them and force closure when the context expires. |

Both endpoints require TLS 1.3, `SecP384r1MLKEM1024` and `TLS_AES_256_GCM_SHA384`. Go TLS runs on the client. The server uses OpenSSL via cgo to restrict the TLS 1.3 cipher suite. The hybrid group does not determine the certificate signature algorithm.

Defaults are 256 connections including pending sessions, 16 handshakes and 10 seconds for server handshake and delivery. MessageConfig defaults to 1 MiB per frame (maximum 16 MiB) and 30 seconds per frame. The listener shares a 64 MiB body budget. Data frames use a type byte and a four-byte big-endian body length. Empty messages are valid.

Enable `EnablePing` on both ends to use `Ping(ctx)`. Schedule it in your application at most once per second with one outstanding request. Keep calling `Receive` so queued data cannot block PONG. Match errors with `errors.Is`. Pre-send `ErrMessage` or `ErrCapacity` allows a smaller or later retry. Reconnect after invalid incoming frames. See [all methods and errors](docs/index.html#api).

### Development

Run these checks from the repository root. The loopback tests use temporary identities. Benchmark results describe this machine. Go allocation counters exclude OpenSSL.

```sh
go build -buildvcs=false ./...
go vet -buildvcs=false ./...
EAYSTCP_REQUIRE_TCP=1 go test -buildvcs=false -count=1 ./...
EAYSTCP_REQUIRE_TCP=1 go test -buildvcs=false -race -count=1 -timeout 120s ./...
EAYSTCP_REQUIRE_TCP=1 go test -buildvcs=false -run '^$' -bench '^BenchmarkTCP' -benchmem -count=3 .
```

[Contributing](AGENTS.md) · [Test results](REPORT.md) · [Open work](quests.md) · [Handoff](HANDOFF.md)

## Türkçe

Go için sunucu kimliğini doğrulayan şifreli TCP akışı. İlk prototip yalnızca TLS 1.3, `SecP384r1MLKEM1024` ve `TLS_AES_256_GCM_SHA384` profilini kabul eder. [Yerel TCP testleri](REPORT.md#yerel-tcp-doğrulaması) geçti. Bağımsız güvenlik incelemesi henüz tamamlanmadı. Üretimde kullanmayın.

EaysTcp geliştirilirken kod yazımı, testler ve dokümantasyon için yapay zekâ desteği alındı.

[Türkçe kullanım kılavuzu](docs/tr.html) · [Geliştirme ve devir notları](HANDOFF.md) · [Görevler](quests.md) · [Test raporu](REPORT.md)

Ctrl+K veya ⌘K ile kılavuzda arama yapabilir, ok tuşları ve Enter ile sonuç seçebilirsiniz. Kılavuzu yerelde okumak için `docs/tr.html` dosyasını tarayıcıda açın. [Kılavuzun güncellenmesi ve GitHub Pages yayını](HANDOFF.md#kullanım-kılavuzu-ve-github-pages) için devir notlarına bakın.

## Yerel deneme

Go 1.27, etkin cgo, C derleyicisi, pkg-config ve hibrit grubu destekleyen OpenSSL geliştirme dosyaları gerekir. Sunucu sistemdeki OpenSSL kütüphanesine bağlanır. Bu derleme bağımlılığı şu anda istemci örneği için de geçerlidir.

Depo kökünde aşağıdaki komutları çalıştırın. Sertifika komutu yalnızca yerel deneme içindir. Mevcut dosyaları korumak için boş bir dizinde anahtar üretin.

```sh
pkg-config --modversion openssl
openssl list -tls-groups | grep SecP384r1MLKEM1024
demo=$(mktemp -d)
openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:P-256 -noenc \
  -subj /CN=localhost -addext 'subjectAltName=IP:127.0.0.1' -days 1 \
  -keyout "$demo/key.pem" -out "$demo/cert.pem"
go build -buildvcs=false -o "$demo/" ./examples/...
echo "$demo"
cd "$demo"
./server
```

İkinci terminalde yazdırılan dizine geçin ve `./client` çalıştırın. Beklenen çıktı `Merhaba EaysTcp!`. Sunucuyu Ctrl+C ile durdurun. İstemciye yalnızca açık sertifikayı dağıtın.

### İki terminalde dört uygulama

İlk terminalde yazdırılan dizine ikinci terminalden de `cd` ile geç. Ham sunucuyu durdurduktan sonra iki terminalde de bu dizinde kal. Her satırda önce soldaki komutu çalıştır.

| Örnek | Terminal 1 | Terminal 2 | Beklenen davranış |
| --- | --- | --- | --- |
| [Ham akış](examples/server/main.go) | `./server` | `./client` | `Merhaba EaysTcp!` döner. Sonraki örnekten önce sunucuyu Ctrl+C ile durdur. |
| [Mesaj ve ping](examples/messages/main.go) | `./messages -server` | `./messages` | İstemci PONG ve mesaj yanıtını alır, iki uç da kapanır. |
| [Doğrudan sohbet](examples/chat/main.go) | `./chat -listen` | `./chat` | İki tarafta da yazıp Enter ile gönder. Çıkmak için `/quit` yaz. |
| [Hesap makinesi](examples/calculator/main.go) | `./calculator -server` | `./calculator 6 '*' 7` | Sunucu `OK 42` döndürür. Denemeler bitince Ctrl+C ile durdur. |

**P2P sohbet.** Bir eş `127.0.0.1:8444` adresinde tek bağlantı kabul eder. Diğeri [demo.Dial](examples/internal/demo/client.go) ile sertifikasını doğrular. Aracı sunucu veya otomatik eş keşfi yoktur. İki uç aynı anda okuyup yazabilir. Mesaj başına sınır 4.096 bayt, bekleyen okumanın süresi beş dakikadır. Boş çerçeve sohbeti sonlandırır. Dinleyen eş bağlanan kişinin kimliğini doğrulamaz. [İki bilgisayarda deneme](docs/tr.html#chat) için hedef IP’yi sertifikaya ekle.

**Hesap makinesi.** İstemci `127.0.0.1:8445` adresine iki sayı ve işlemi boşlukla ayırarak gönderir. Sunucu her bağlantıda bir istek işler, değerleri doğrular ve hesabı yapar. Ondalık ayıracı noktadır. Bash’in dosya adlarını yerleştirmemesi için çarpma işaretini tırnak içine al. İlk sayı negatifse önüne `--` koy. Kayan noktalı hesaplarda yuvarlama olabilir.

```sh
./calculator 8 + 4       # OK 12
./calculator -- -3 - 5   # OK -8
./calculator 6 '*' 7     # OK 42
./calculator 7 / 2       # OK 3.5
./calculator 1 / 0       # ERR division by zero
```

## API

Yayınlandıktan sonra kendi Go modülünde `go get github.com/hackpatato/EaysTcpLib` çalıştır. [Tüm işlevler ve hata durumları](docs/tr.html#api) kılavuzda açıklanıyor.

Modül yolu `github.com/hackpatato/EaysTcpLib`, paket adı `eaystcp`. [Sunucu](examples/server/main.go) ve [istemci](examples/client/main.go) örnekleri doğrudan bu modülü kullanır.

- `eaystcp.Listen(address, certFile, keyFile)` PEM zincirini ve özel anahtarı yükler. `Accept()` el sıkışması tamamlanmış bir `net.Conn` döndürür. Her bağlantıyı kullanımdan sonra kapatın.
- `eaystcp.DialContext(ctx, address)` sistem kökleriyle hedef adını doğrular. `eaystcp.Client{Roots: pool}` yalnızca belirtilen köklere güvenir. Sistem köklerini korumak için havuzu `x509.SystemCertPool()` ile başlatın.
- TCP bir bayt akışıdır. Mesaj sınırlarını uygulama belirler. Okuma ve yazma sürelerini `SetReadDeadline` ve `SetWriteDeadline` ile yönetin.
- `Server` varsayılan olarak bekleyenler dahil 256 bağlantı ve 16 eşzamanlı el sıkışması kabul eder. Doluyken yeni bağlantıyı kapatır. El sıkışması ve sunucuda teslim bekleme süresi toplam 10 saniyedir.
- Dinleyicide `Close()` teslim edilmiş bağlantıları korur. `Shutdown(ctx)` el sıkışması işlemlerinin bitmesini ve teslim edilen bağlantıların kapanmasını bekler. Süre dolduğunda kalan bağlantıları zorla kapatır ve bağlam hatasını döndürür. Temizliğin tamamlanmasını beklemek için yeni bir bağlamla tekrar çağrılabilir.

## Uyumluluk denemesi

Linux, Go 1.27.5 ve OpenSSL 4.1.1 ile [TestHandshake](tls_test.go) iki uçta profili denetledi ve her yönde 48.000 baytı doğruladı. Deneme aynı süreçte `net.Pipe` kullandı. [TestTCP](listener_test.go) soket izni gerektirir.

Go sunucusu denemesinde AES-128-GCM seçildi. [Config.CipherSuites](https://pkg.go.dev/crypto/tls#Config) TLS 1.3 seçimini yönetmez. İstemcide `VerifyConnection` uyumsuz seçimi reddeder. Sunucu bu yüzden [OpenSSL](https://docs.openssl.org/master/man3/SSL_CTX_set_cipher_list/) ile yalnızca hedef takımı sunar.

Hibrit anahtar anlaşması sertifika imzasından bağımsızdır. Örnek ECDSA imzası kullanır. Sunucu istemci kimliğini doğrulamaz. Uygulama yetkilendirmesi ve ağ kapasitesini aşan trafiğin engellenmesi kapsam dışındadır.

```sh
go test -v ./...
go test -race ./...
go vet -buildvcs=false ./...
```

## İsteğe bağlı mesajlaşma

Her iki uçta aynı modu seçin. Mesajlaşma ve ham akış arasında otomatik geçiş yoktur. Sunucuda `listener.AcceptMessages(eaystcp.MessageConfig{})` kullanın. İstemcide sistem kökleriyle örnek kullanım aşağıdadır.

```go
client := eaystcp.Client{}
conn, err := client.DialMessages(ctx, address, eaystcp.MessageConfig{})
if err != nil {
    return err
}
defer conn.Close()
if err := conn.Send([]byte("merhaba")); err != nil {
    return err
}
reply, err := conn.Receive()
```

`MessageConn` üzerinden `Send`, `Receive`, `Ping` ve `Close` çağrılabilir. Beş baytlık başlığın ilk baytı veri türüdür (`0x01`). Sonraki dört bayt yalnızca gövde uzunluğunu işaretsiz, büyük bayt önce (big-endian) biçiminde taşır. Sıfır uzunluk boş mesajdır. Bilinmeyen tür, aşırı uzun gelen mesaj veya eksik aktarım bağlantıyı kapatır.

- `MaxBytes` varsayılanı 1 MiB, üst sınırı 16 MiB. `Timeout` her çerçeve için varsayılan 30 saniyedir. Süre okuma veya yazma kilidi alındığında başlar ve her baytta yenilenmez.
- Bağlantı başına aynı anda bir gövde okunur. Yazılmakta olan ve bekleyen çerçeveler başlıklarla birlikte en fazla iki azami çerçeve kadar yer tutabilir. Dinleyici başına eşzamanlı gelen ve giden gövde bütçesi 64 MiB'dir. Teslim edilen mesajların belleği uygulamanın sorumluluğundadır.
- Gönderim öncesi boyut veya kapasite reddinde bağlantı kullanılabilir. `errors.Is` ile `eaystcp.ErrMessage`, `eaystcp.ErrCapacity`, `io.ErrUnexpectedEOF` ve `os.ErrDeadlineExceeded` kontrol edilebilir.

## İsteğe bağlı canlılık kontrolü

Her iki uçta `MessageConfig{EnablePing: true}` kullanın. Varsayılan modda ve ham akışta kontrol baytı gönderilmez. İstemci ve sunucu TLS içinde `0x04` başlığını karşılıklı doğrular. Kurulumun tamamlanması için iki tarafın da mesajlaşma çağrısını başlatması gerekir.

```go
ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
defer cancel()
if err := conn.Ping(ctx); err != nil {
    return err
}
```

`Ping` çağrısı tek bir istek gönderir. Periyodik gönderim uygulamanın sorumluluğundadır. PING (`0x02`), PONG (`0x03`) ve açılış (`0x04`) yalnızca beş baytlık başlıktan oluşur. Uzunlukları sıfırdır. Her yönde saniyede bir PING kabul edilir. Bekleyen istek varken veya süre dolmadan yeni yerel çağrı `ErrPingBusy` döndürür. Özellik kapalıysa sonuç `ErrPingDisabled` olur.

Canlılık modunda arka planda tek okuyucu çalışır. Her okuma, boşta bekleme dahil `Timeout` ile sınırlıdır. Uygulama gelen veriyi `Receive` ile sürekli tüketmelidir. Teslim bekleyen tek mesaj kontrol trafiğini de bekletir. Yanıt süresi dolarsa, başlamış istek iptal edilirse veya beklenmeyen PONG gelirse bağlantı kapanır.

## İşletim

`listener.Stats()` etkin ve bekleyen bağlantıları, mesaj gövdeleri için ayrılan baytları, kapasite retlerini, başarısız el sıkışmalarını ve geçersiz mesaj sayılarını verir. Kütüphane eş başına günlük kaydı üretmez. `AcceptTimeouts`, TLS tamamlandığı halde kalan süre içinde uygulamanın teslim almadığı bağlantıları sayar. Bu durumda `HandshakeErrors` artmaz. Bu sayaçları sabit aralıklarla okuyun. `eaystcp.OpenSSLVersion()` sunucunun çalışma anında kullandığı sürümü bildirir.

## Dağıtım ve doğrulama

Bu sürümde sunucu kimlik doğrulaması zorunludur. İstemci sertifikalarının dağıtımı, yenilenmesi ve iptali için bir güven modeli belirlenene kadar mTLS kapsam dışındadır. İstemci erişim yetkisini uygulamada doğrulayın. Sunucuda dosya tanıtıcısı sınırını ve TCP kabul kuyruğunu yük testlerine göre ayarlayın. Ağ doygunluğu için üst ağda trafik sınırlaması ve DDoS koruması kullanın.

[CI](.github/workflows/test.yml) gerçek TCP testinin atlanmasını hata sayar. Aynı koşulu yerelde `EAYSTCP_REQUIRE_TCP=1 go test -v ./...` ile uygulayabilirsiniz. [Prototip raporu](REPORT.md) yerel ölçümleri ve açık işleri içerir.

## Yerel TCP doğrulaması

Aşağıdaki komut yalnızca yerel makinede `127.0.0.1` adresinde geçici portlar kullanır. Testler kendi sertifikalarını üretir. İnternet bağlantısı ve yönetici yetkisi gerekmez.

```sh
EAYSTCP_REQUIRE_TCP=1 go test -buildvcs=false -count=1 -timeout 45s -v -run '^TestTCP' .
```

`TestTCP` TLS profilini ve çift yönlü aktarımı, `TestTCPConcurrent` dört istemciyi, iptali ve zaman aşımını sınar. `TestTCPMessages` güvenilmeyen sertifikayı reddettikten sonra yeni bir istemciyle PING/PONG ve mesaj aktarımını doğrular.

`socket: operation not permitted` hatası, işletim sisteminin soket oluşturma isteğini reddettiğini gösterir. Bu aşamada port seçimi ve TLS el sıkışması henüz başlamamıştır. Komutu yerel TCP erişimi olan bir terminalde veya CI üzerinde çalıştırın. Üç testin de `PASS` verdiğini kontrol edin.

## Yerel TCP performansı

```sh
EAYSTCP_REQUIRE_TCP=1 go test -buildvcs=false -run '^$' -bench '^BenchmarkTCP' -benchmem -benchtime=1s -count=3 -timeout 90s .
```

- `BenchmarkTCPConnectClose` her turda TCP bağlantısını kurar, TLS el sıkışmasını ve sunucunun kabulünü tamamlar, iki ucu kapatır. `connections/s` saniyede tamamlanan bu döngülerin sayısıdır.
- `BenchmarkTCPTransfer` açık bir TLS bağlantısında istemciden sunucuya 32 KiB bloklar yazar. `MB/s` yazma döngüsünün hızıdır. Ölçüm bittikten sonra sunucunun tüm baytları aldığını kontrol eder.

Her iki ölçüm de aynı makinede çalışır. `B/op` yalnızca Go tarafındaki tahsisleri kapsar. Linux CI üç farklı test sürecinde üçer tekrar çalıştırır. İlk turdaki değişkenliği incelemek için yukarıdaki komutu üç kez çalıştırıp her sürecin ilk sonucunu kendi sonraki iki sonucuyla karşılaştırın.

### Bağlantı süresini aşamalara ayırma

```sh
EAYSTCP_REQUIRE_TCP=1 go test -buildvcs=false -run '^$' -bench '^BenchmarkConnectionPhases$' -benchtime=250x -count=5 .
```

Her turda 250 yerel bağlantı açılır. İşlem başına ortalama süreler nanosaniye cinsindendir.

- `dial-ns/op` TCP bağlantısının kurulmasını ölçer.
- `tls-ns/op` istemcinin TLS el sıkışmasını ve sunucuyu doğrulamasını kapsar. Sunucunun yanıtı beklenirken geçen süre de dahildir.
- `accept-ns/op` istemci hazır olduktan sonra sunucudaki `Accept` çağrısının süresidir.
- `close-ns/op` iki ucun kapatılmasını ölçer.

Sunucu eşzamanlı çalışır. Bu değerler istemciden gözlenen ardışık sürelerdir. Ölçüm ek saat okumaları içerdiğinden toplam bağlantı hızı için `BenchmarkTCPConnectClose` kullanın.

## Linux üzerinde uzun süreli TCP testi

Depo kökünde çalıştırın. Test yalnızca `127.0.0.1:0` üzerinde çalışır. Her bağlantıda tek bir 32 KiB mesaj gönderir ve yanıtı bayt bayt doğrular. Aynı anda tek oturum açar ve yaklaşık 50 ms aralıkla yeni bağlantı başlatır.

```sh
EAYSTCP_REQUIRE_TCP=1 EAYSTCP_SOAK=10m go test -buildvcs=false -count=1 -v -timeout 12m -run '^TestTCPSoak$' .
```

`EAYSTCP_SOAK` 1 saniye ile 30 dakika arasında bir Go süresi alır. Test zaman aşımını süreden en az 30 saniye uzun tutun. Bu komut varsayılan olarak tek tur çalıştırır.

- `baseline` ısınma sonrası, `active` açık oturum, `idle` yük sonrası ve `shutdown` dinleyici kapandıktan sonraki örneklerdir.
- `rssKiB` iki ucu da içeren sürecin yerleşik belleğini, `heapKiB` Go tarafından ayrılmış güncel yığın belleğini gösterir. RSS tek başına sızıntı kanıtı değildir.
- Her oturumdan sonra dinleyici sayaçları sıfır olmalıdır. Yük sonrasında açık tanıtıcı sayısı başlangıcı ikiden fazla aşarsa test başarısız olur.

Soket izni olmayan Linux ortamında aynı akışı işletim sistemi borularıyla sınamak için `EAYSTCP_PIPE_SOAK=30s go test -buildvcs=false -count=1 -v -timeout 70s -run '^TestPipeSoak$' .` kullanın. Bu sonuçları TCP ölçümlerinden ayrı tutun.


### Aynı süreçte yük ve dinlenme

Aşağıdaki Linux testi aynı dinleyicide üç tur çalışır. Her turda üç dakika yükten sonra on saniye bekler. CI normal koşuda üç kısa tur (tur başına 3 saniye yük), elle başlatıldığında ayrıca aşağıdaki uzun testi çalıştırır.

```sh
EAYSTCP_REQUIRE_TCP=1 EAYSTCP_SOAK=3m EAYSTCP_SOAK_CYCLES=3 go test -buildvcs=false -count=1 -v -timeout 12m -run '^TestTCPSoak$' .
```

- `EAYSTCP_SOAK_CYCLES` hem TCP hem boru testinde 1–10 tur seçer. Tek turda bekleme yoktur. Çoklu turda her dinlenme süresi yük süresinin beşte biri, en fazla 10 saniyedir. Toplam yük, dinlenme ve 30 saniye pay birlikte 50 dakikayı geçemez. Go test zaman aşımını bu toplamın üzerinde tutun.
- `loadEnd` son mesajdan hemen sonra, `idle` ise bekleme ve Go çöp toplama sonrasında alınır. Aynı fazı turlar arasında karşılaştırın. `completed` birikimli oturum sayısıdır.
- `goSysMinusReleasedKiB` Go çalışma zamanının Sys − HeapReleased değeridir. `glibcUsedKiB` ve `glibcMappedKiB` glibc mallinfo2 içindeki uordblks ve hblkhd değerleridir. Destek yoksa ikisi de -1 olur. Bunlar süreç genelindeki ölçümlerdir. RSS ile toplanamaz ve OpenSSL kullanımını tek başına göstermez.

### Linux üzerinde bellek karşılaştırması

`TestPipeAllocationBatches` aynı dinleyicide dokuz kez 1.200 TLS oturumu açar. Her turdan sonra bir saniye bekler ve Go çöp toplama sonrasında ölçüm alır. Bu deney işletim sistemi boruları kullanır. TCP testindeki 50 ms aralık uygulanmaz. Yalnızca glibc kullanılan Linux sistemlerinde aşağıdaki üç koşulu karşılaştırın.

```sh
d=$(mktemp -d)
go test -buildvcs=false -c -o "$d/eaystcp.test" .
(
  export EAYSTCP_ALLOC_BATCHES=1
  GOMAXPROCS=24 "$d/eaystcp.test" -test.v -test.timeout 6m -test.run '^TestPipeAllocationBatches$'
  GOMAXPROCS=24 GLIBC_TUNABLES=glibc.malloc.tcache_count=0 "$d/eaystcp.test" -test.v -test.timeout 6m -test.run '^TestPipeAllocationBatches$'
  GOMAXPROCS=1 "$d/eaystcp.test" -test.v -test.timeout 6m -test.run '^TestPipeAllocationBatches$'
)
```

Her süreçte `idle` satırlarındaki `glibcUsedKiB`, `rssKiB` ve `threads` değerlerini karşılaştırın. `threads` işletim sistemi iş parçacıklarını, `goroutines` Go görevlerini sayar. İkinci komutta [glibc iş parçacığı önbelleği](https://sourceware.org/glibc/manual/latest/html_node/Memory-Allocation-Tunables.html) yalnızca o deneme için kapatılır. Üçüncü koşul Go kodunun paralelliğini sınırlar. Her iki değişiklik de ölçüm amaçlıdır.
