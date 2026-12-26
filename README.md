# EaysTcp

Go için sunucu kimliğini doğrulayan şifreli TCP akışı. İlk prototip yalnızca TLS 1.3, `SecP384r1MLKEM1024` ve `TLS_AES_256_GCM_SHA384` profilini kabul eder. [Yerel TCP testleri](REPORT.md#yerel-tcp-doğrulaması) geçti. Bağımsız güvenlik incelemesi henüz tamamlanmadı. Üretimde kullanmayın.

[Türkçe kullanım kılavuzu](docs/index.html) · [Geliştirme ve devir notları](HANDOFF.md) · [Görevler](quests.md) · [Test raporu](REPORT.md)

Kılavuzu yerelde okumak için `docs/index.html` dosyasını tarayıcıda açın. [Kılavuzun güncellenmesi ve GitHub Pages yayını](HANDOFF.md#kullanım-kılavuzu-ve-github-pages) için devir notlarına bakın.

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
go build -buildvcs=false -o "$demo/server" ./examples/server
go build -buildvcs=false -o "$demo/client" ./examples/client
echo "$demo"
cd "$demo"
./server
```

İkinci terminalde yazdırılan dizine geçin ve `./client` çalıştırın. Beklenen çıktı `Merhaba EaysTcp!`. Sunucuyu Ctrl+C ile durdurun. İstemciye yalnızca açık sertifikayı dağıtın.

## API

Modül yolu şimdilik `eaystcp`. [Sunucu](examples/server/main.go) ve [istemci](examples/client/main.go) örnekleri doğrudan bu modülü kullanır.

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
