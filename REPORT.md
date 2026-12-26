# EasyTcp prototip doğrulaması

## English verification summary

Linux amd64, Go 1.27.5 and OpenSSL 4.1.1 were used locally. Build, vet, loopback tests, race checks and both guide freshness checks passed. All five binaries ran with a temporary certificate. The chat exchanged messages in both directions and closed on /quit. The calculator handled all four operators, negative numbers, division by zero and an invalid operator, then served another valid request.

The earlier [TCP benchmark](#tampon-değişikliği-sonrası-tcp) reported a median of 2,580.93 MB/s for 32 KiB writes and 186.8 sequential connection cycles per second. These loopback measurements varied with CPU conditions. They do not establish multi-user capacity. Local vulnerability and selected leak checks reported no findings within their scope. Cross-platform CI results, OpenSSL advisory review and independent security review remain open.

Linux amd64 üzerinde Go 1.27.5 ve OpenSSL 4.1.1 kullanıldı. İstemci Go TLS, sunucu cgo üzerinden OpenSSL kullanır. Anahtar anlaşması SecP384r1MLKEM1024, şifre takımı TLS_AES_256_GCM_SHA384, protokol TLS 1.3 olarak doğrulandı. Sunucu oturum biletlerini ve oturum önbelleğini kapatır. TLS Heartbeat kullanılmaz. Mesaj modunda isteğe bağlı PING/PONG desteği vardır. [TestOpenSSLVersion](lifecycle_test.go) yüklenen kitaplığın OpenSSL 4.1.1 olduğunu doğruladı.

## Ad düzeltmesi · 26 Aralık 2026

Go modül yolu `github.com/hackpatato/EasyTcpLib`, paket adı `easytcp` ve test değişkenlerinin ön eki `EASYTCP_` olarak düzeltildi. İki kılavuz yeniden üretildi. Derleme, vet, kılavuz güncellik testleri ve `EASYTCP_REQUIRE_TCP=1` ile normal ve yarış denetimli testler geçti. `git remote -v` yeni GitHub adresini her iki yönde de gösterdi. `git ls-remote origin HEAD` ile `d02fdfe` doğrulandı. Canlı Pages adresleri doğrulanmadı.

## Sonuçlar

- [TestTwoProcesses](process_test.go) iki ayrı Go süreci arasında çift yönlü TLS aktarımını işletim sistemi borularıyla doğruladı. [TestHandshake](tls_test.go) aynı süreçte iki yönde 48.000'er baytı denetledi.
- [TestRejectOtherSuite](tls_test.go) Go sunucusunun uyumsuz seçiminin reddini sınadı. Go TLS 1.3 için CipherSuites ayarını kullanmaz. VerifyConnection seçilmiş takımı denetler. Hedef takımı sunucuda OpenSSL seçtirir.
- [TestHandshakeCapacity](listener_test.go) bekleyen el sıkışmasının süre sonunda kapasiteyi bıraktığını doğruladı. Varsayılan 256 toplam bağlantı, 16 bekleyen el sıkışması ve 10 saniye sınırı uygulanır.
- [Mesaj testleri](message_test.go) 64 MiB ortak bütçeyi, geçersiz çerçeveleri ve yavaş istemci durumlarını kapsar. FuzzFrame dört saniyelik yerel çalışmada 150.283 girdi işledi. Hata görülmedi.
- Kullanıcının kendi terminalinde bu geliştirme turundan önce çalıştırdığı `./.tools/bin/govulncheck ./...` taraması “No vulnerabilities found.” sonucunu verdi. Bu sonuç yeni değişiklikleri veya sistem OpenSSL kitaplığını kapsamaz.
- [Kontrol testleri](ping_test.go) sabit yanıtı, bozuk ve eksik başlıkları, beklenmeyen PONG durumunu, iptali ve zaman aşımını sınadı. FuzzControl beş saniyede 128.418 girdi işledi.
- TestMixedTLSLoad aynı dinleyicide yavaş okuma, yarım kalan mesaj ve aşırı PING trafiğini oluşturdu. Yük kalktığında etkin bağlantı ve ayrılmış mesaj baytı sayaçları sıfırlandı. Yeni bağlantı mesaj aktarabildi.
- [TestConnectionLifecycle](lifecycle_test.go) Linux üzerinde iki yönlü işletim sistemi boruları kullanır. Her çalışmada 40 TLS bağlantısı ve 40 iptal denenir. Aşağıdaki üç tekrarda 120 bağlantı ve 120 iptal sonrasında tüm örnekler aynı kaldı. Her örnekte 3 goroutine, 6 açık dosya tanıtıcısı ve bellekte 3 Go zamanlayıcı nesnesi ölçüldü.

```sh
GOMAXPROCS=2 go test -count=3 -timeout 60s -memprofilerate=1 -v -run '^TestConnectionLifecycle$' .
```

Tam örnekleme açıkken test, süre sınırlarından ve çöp toplama turlarından sonra Go bellek profilindeki zamanlayıcı nesnelerini sayar. Bu sayı etkin zamanlayıcılardan daha geniştir. İşletim sisteminin tüm zamanlayıcılarını veya OpenSSL belleğini kapsamaz. Normal test çalışmasında ölçülmeyen değerler `-1` ile gösterilir.

## Bağlantı ve hata yolları

- [TestTerminalErrorReleasesSlot](lifecycle_test.go) düzeltmeden önce beklenmeyen EOF sonrasında etkin bağlantı sayısını 1 olarak ölçtü. Düzeltme sonrasında kalıcı okuma ve yazma hatalarında sayaç 0 oldu. Yeni istemci kabul edildi ve kapanış tamamlandı. Geçici okuma zaman aşımında sayaç 1 kaldı.
- [TestErrorsOmitPrivateData](tls_test.go) geçersiz anahtar ve aşırı uzun mesaj hatalarında test dizisinin hata metnine girmediğini, bozuk gelen çerçevede taşımanın kapandığını doğruladı.
- [TestShutdownWaitsForHandshake](listener_test.go) düzeltmeden önce bekleyen bir TLS işlemi varken `Shutdown` çağrısının başarı döndürdüğünü gösterdi. Artık süre dolarsa bağlam hatası dönüyor. İkinci çağrı işlem tamamlandıktan sonra başarılı oluyor. İlgili kapanış testleri yarış denetimiyle 10 tekrarı geçti.

## Yerel TCP doğrulaması

Kullanıcının terminalinde `127.0.0.1:0` üzerinden [üç TCP testi](listener_test.go) de geçti. Paket toplam süresi 0,075 saniyeydi. Codex ortamında soket izni olmadığı için bu sonuçlar kullanıcının paylaştığı çıktıya dayanıyor.

```sh
EASYTCP_REQUIRE_TCP=1 go test -buildvcs=false -v -count=1 -timeout 45s -run '^TestTCP' .
```

- `TestTCP` çift yönlü aktarımı doğruladı. İstemci TLS 1.3, `SecP384r1MLKEM1024` ve `TLS_AES_256_GCM_SHA384` bildirdi. [Sunucu](openssl.go) aynı profili doğruladıktan sonra bağlantıyı kabul etti.
- `TestTCPConcurrent` dört eşzamanlı istemciyi, bağlantı iptalini, okuma zaman aşımını ve temiz kapanışı doğruladı.
- `TestTCPMessages` güvenilmeyen sertifikayı reddettikten sonra yeni bağlantıda PING/PONG ve çift yönlü mesaj aktarımını doğruladı.

## Ölçümler

Intel Core i7-14650HX üzerinde `go test -bench=. -benchtime=300ms -benchmem` ile net.Pipe üzerinden tek örnek ölçüm alındı. El sıkışması ortalama 7,27 ms, saniyede 137,5 bağlantı ve işlem başına 141.947 bayt Go tahsisi ölçüldü. 32 KiB yazmalarda istemciden sunucuya aktarım 199 MB/s oldu. Go tahsis ölçümü OpenSSL belleğini kapsamaz. Sonuçlar gerçek ağ kapasitesini göstermez.

### Son yerel çalışma

Aynı işlemcide `go test -run '^$' -bench '^Benchmark(Handshake|Transfer)$' -benchtime=1s -count=3 -benchmem .` ile alınan üç `net.Pipe` örneğinin ortanca değerleri 2,19 ms, 456,9 bağlantı/s ve 277,83 MB/s oldu. Aktarım hızı 231,44 ile 517,12 MB/s arasında değişti. Tüm tekrarlarda alınan bayt sayısı beklenen değerle eşleşti.

[Yerel TCP performans ölçümleri](TESTING.md#yerel-tcp-performansı) Linux CI işine eklendi. Codex ortamında soket açma izni olmadığı için iki TCP benchmark’ı atlandı. Git bilgilerine erişilemediği için `GOFLAGS=-buildvcs=false` ile derleme, `go vet ./...`, normal testler ve yarış denetimi çalıştırıldı. Soket gerektirmeyen testler geçti. Güncel `govulncheck` denemesi `vuln.go.dev` adresi çözümlenemediğinden sonuç vermedi.

## TCP performans sonuçları

Kullanıcının terminalinde Linux amd64, Intel Core i7-14650HX üzerinde [yerel TCP komutuyla](TESTING.md#yerel-tcp-performansı) iki benchmark da üçer kez geçti. Toplam süre 7,256 saniyeydi. Her aktarımda TLS 1.3, `SecP384r1MLKEM1024` ve `TLS_AES_256_GCM_SHA384` kaydedildi.

| Ölçüm | 1. koşu | 2. koşu | 3. koşu | Ortanca |
| --- | ---: | ---: | ---: | ---: |
| Bağlantı kurma ve kapatma (ms) | 6,987 | 3,052 | 2,796 | 3,052 |
| Bağlantı/s | 143,1 | 327,6 | 357,6 | 327,6 |
| Go bayt/bağlantı | 142.530 | 140.902 | 140.955 | 140.955 |
| Go tahsisi/bağlantı | 503 | 469 | 469 | 469 |
| Aktarım (MB/s) | 1.039,40 | 1.027,20 | 926,34 | 1.027,20 |
| Go bayt/32 KiB yazma | 32.766 | 32.779 | 34.967 | 32.779 |
| Go tahsisi/32 KiB yazma | 2 | 2 | 2 | 2 |

Bağlantı süresi TCP kurulumu, TLS el sıkışması, kabul ve iki ucun kapanışını içerir. İlk koşu diğer ikisinden iki kat uzun sürdü. Nedeni bu çıktıyla belirlenemiyor. Aktarım testi aynı makinede açık bir TLS bağlantısına yazma hızını ölçer. Sonuçlar uzak ağ kapasitesini göstermez. Go tahsisleri OpenSSL belleğini kapsamaz.

## Genişletilmiş kaynak testi

```sh
EASYTCP_EXTENDED=1 GOMAXPROCS=2 go test -buildvcs=false -count=1 -timeout 5m -memprofilerate=1 -v -run '^TestExtendedLifecycle$' .
```

Linux üzerinde [TestExtendedLifecycle](lifecycle_test.go) aynı dinleyicide işletim sistemi borularıyla 1.000 TLS bağlantısı ve 1.000 iptal çalıştırdı. Son koşu 18,96 saniye sürdü. Her 100 döngüde alınan on örneğin tamamında 3 goroutine, 6 açık dosya tanıtıcısı ve 2 Go zamanlayıcı nesnesi ölçüldü. Etkin bağlantı, bekleyen bağlantı ve ayrılmış mesaj baytı sayaçları her örnekte sıfırdı. Bu test gerçek TCP soketlerini veya OpenSSL bellek kullanımını ölçmez.

[TestAcceptTimeoutReleasesCapacity](listener_test.go) yarış denetimiyle art arda beş kez geçti. TLS tamamlandıktan sonra teslim süresi dolduğunda `AcceptTimeouts` bir arttı, `HandshakeErrors` sıfırda kaldı ve tek bağlantılık kapasite yeni istemciye açıldı. Derleme, `go vet`, normal testler ve yarış denetimi geçti. Bu ortamda gerçek TCP testleri soket izni nedeniyle atlandı.

## Aktarım tahsislerinin incelenmesi

Yukarıdaki gerçek TCP sonuçları değişiklik öncesine aittir. Bu inceleme Linux amd64 üzerinde Go 1.27.5, OpenSSL 4.1.1 ve `net.Pipe` kullanır. Testte istemci 32 KiB bloklar yazar, sunucu alır. Ölçüm iki ucun Go tahsislerini birlikte içerir.

- Değişiklik öncesinde `BenchmarkTransfer` 65.621 B/op, 4 allocs/op ve 527,53 MB/s gösterdi. Örneklenen Go tahsis hacminin %99,34’ü [stream.receive](openssl.go) içindeki `BIO_write` çağrısına aitti. Bu değer bellekte kalıcı olarak tutulan miktarı ölçmez.
- Aynı 16 KiB dizinin dilimini hem okumada hem cgo çağrısında kullanınca üç tekrarda 4, 0 ve 2 B/op ölçüldü. Her üçünde de raporlanan değer 0 allocs/op oldu. Hızlar 747,44, 830,72 ve 836,22 MB/s idi. Bu farkı gerçek TCP’ye genellemeden önce [TCP komutunu](TESTING.md#yerel-tcp-performansı) yeniden çalıştırın.
- `BenchmarkHandshake` için beş ayrı bellek içi turda 2,27, 2,37, 2,22, 2,40 ve 1,95 ms ölçüldü. Kullanıcının ilk TCP turundaki yavaşlığın nedeni belirsiz. Bu test TCP kurulumunu kapsamaz.
- Derleme, vet, normal testler, yarış denetimi ve `GOEXPERIMENT=cgocheck2 go test -count=1 .` geçti. Yerel TCP gerektiren testler atlandı. Kılavuzdaki sertifika üretimi ve üç örneğin derlenmesi doğrulandı. Firefox başlangıçta çöktüğü için görsel doğrulama bekliyor.

Profil almak için depo kökünde çalıştırın.

```sh
d=$(mktemp -d)
go test -buildvcs=false -run '^$' -bench '^BenchmarkTransfer$' -benchtime=1s -memprofile="$d/mem" -o "$d/test" .
go tool pprof -alloc_space -top "$d/test" "$d/mem"
go test -buildvcs=false -run '^$' -bench '^BenchmarkHandshake$' -count=5 -benchtime=1s .
```

## Linux yük testi

[TestPipeSoak ve TestTCPSoak](soak_linux_test.go) aynı TLS bağlantı ve mesaj denetimlerini kullanır. Yerel Linux koşusunda `EASYTCP_PIPE_SOAK=30s go test -buildvcs=false -count=1 -v -timeout 70s -run '^TestPipeSoak$' .` işletim sistemi boruları üzerinden ısınma dışında 601 oturum tamamladı. Her oturumda 32 KiB mesajın tamamı geri alındı. Oturumlar arasında bütün dinleyici sayaçları sıfırdı.

| Aşama | Süreç RSS (KiB) | Go HeapAlloc (KiB) | Açık tanıtıcı | Goroutine |
| --- | ---: | ---: | ---: | ---: |
| Isınma sonrası | 26.940 | 869 | 6 | 3 |
| Yük sonrası | 30.288 | 902 | 6 | 3 |
| Shutdown sonrası | 30.288 | 911 | 6 | 2 |

RSS yük sırasında örneklenen en yüksek değer olan 31.376 KiB'den geriledi. Başlangıca göre 3.348 KiB yüksek kaldı. Bu kısa koşu uzun vadeli bellek davranışını belirlemeye yetmez. Go HeapAlloc ölçümü OpenSSL tahsislerini içermez.

Derleme, vet, normal testler, yarış denetimi ve kılavuz testi geçti. CI dosyasının YAML ve Linux komutlarının Bash sözdizimi doğrulandı. Codex ortamında soket izni olmadığı için TCP testi atlandı. Linux CI koşusu ve üç ayrı süreçte TCP benchmark sonuçları bekleniyor.

## Gerçek TCP yük testi

Kullanıcının Linux terminalinde [TestTCPSoak](soak_linux_test.go) [10 dakikalık komutla](TESTING.md#linux-üzerinde-uzun-süreli-tcp-testi) 600,04 saniyede geçti. Isınma dışında 12.001 ardışık TLS oturumunda 32 KiB mesaj gönderildi ve geri gelen içerik doğrulandı. Her oturumun sonunda tüm dinleyici sayaçları sıfırdı. Test 50 ms aralıkla oturum başlattığından yaklaşık 20 oturum/s bu senaryonun hızıdır. Azami kapasite ölçülmedi.

| Aşama | Süreç RSS (KiB) | Go HeapAlloc (KiB) | Açık tanıtıcı | Goroutine |
| --- | ---: | ---: | ---: | ---: |
| Isınma sonrası | 26.992 | 868 | 7 | 3 |
| Yük sonrası | 33.952 | 998 | 7 | 3 |
| Shutdown sonrası | 33.952 | 1.006 | 6 | 2 |

Etkin oturum örneklerinde 9 tanıtıcı ve 3 goroutine görüldü. En yüksek örneklenen RSS 34.912 KiB idi. Son beş etkin örnekte RSS 34.488–34.868 KiB aralığında kaldı. Yük sonrası RSS başlangıçtan 6.960 KiB (6,80 MiB), Go HeapAlloc ise 130 KiB yüksekti. Test RSS için eşik uygulamaz. Bu ölçümler artışın kaynağını veya kalıcı bir sızıntı olup olmadığını belirlemeye yetmez.

## Tekrarlı yük ve dinlenme

Linux amd64, Go 1.27.5 ve OpenSSL 4.1.1 ile aynı süreçte [TestPipeSoak](soak_linux_test.go) üç tur çalıştırıldı. Her turda 10 saniye yük, 2 saniye dinlenme ve ardından Go çöp toplama uygulandı. Isınma hariç 603 TLS oturumu 36,04 saniyede tamamlandı. Taşıma için işletim sistemi boruları kullanıldı.

```sh
EASYTCP_PIPE_SOAK=10s EASYTCP_SOAK_CYCLES=3 go test -buildvcs=false -count=1 -timeout 90s -v -run '^TestPipeSoak$' .
```

Bellek değerleri KiB cinsindendir. Oturum sayıları birikimlidir.

| Aşama | Oturum | RSS | HeapAlloc | Sys − HeapReleased | glibc uordblks | Tanıtıcı | Goroutine |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Başlangıç | 0 | 24.760 | 869 | 7.742 | 669 | 6 | 3 |
| Tur 1 yük sonu | 201 | 30.628 | 2.658 | 12.574 | 1.057 | 6 | 3 |
| Tur 1 dinlenme | 201 | 30.664 | 925 | 12.574 | 1.057 | 6 | 3 |
| Tur 2 yük sonu | 402 | 31.008 | 1.748 | 12.654 | 1.124 | 6 | 3 |
| Tur 2 dinlenme | 402 | 31.012 | 940 | 12.654 | 1.124 | 6 | 3 |
| Tur 3 yük sonu | 603 | 31.144 | 1.109 | 12.910 | 1.157 | 6 | 3 |
| Tur 3 dinlenme | 603 | 31.156 | 927 | 12.918 | 1.157 | 6 | 3 |
| Kapanış | 603 | 31.156 | 936 | 12.918 | 1.137 | 6 | 2 |

İlk ve son dinlenme arasında RSS 492 KiB, HeapAlloc 2 KiB, Sys − HeapReleased 344 KiB ve glibc uordblks 100 KiB arttı. glibc hblkhd tabloda yer alan örneklerde sıfırdı. Dinleyici sayaçları her oturum sonrasında sıfırlandı. Bu ölçümler farklı bellek kapsamlarını temsil eder. Artışı OpenSSL’e atfetmek veya sızıntı olmadığı sonucunu çıkarmak için yeterli veri yok.

Derleme, vet, normal testler, üç turlu yarış denetimi, kılavuz testi ve CI dosyasının YAML ve Linux komutlarının Bash sözdizimi denetimleri geçti. Codex ortamında soket izni olmadığı için TCP testi atlandı.

## Üç turlu gerçek TCP testi

Kullanıcının Linux terminalinde [TestTCPSoak](soak_linux_test.go) OpenSSL 4.1.1 ile 570,05 saniyede geçti. [Üç turlu komut](TESTING.md#aynı-süreçte-yük-ve-dinlenme) aynı süreç ve dinleyicide tur başına 3 dakika yük ve 10 saniye dinlenme uyguladı. Her turda 3.601 ardışık TLS oturumu tamamlandı. Her oturumda 32 KiB mesajın geri gelen içeriği doğrulandı ve dinleyici sayaçları sıfırlandı.

Bellek değerleri KiB, oturum sayıları birikimlidir. Dinlenme ölçümü Go çöp toplama sonrasındadır.

| Aşama | Oturum | RSS | HeapAlloc | Sys − HeapReleased | glibc uordblks | Tanıtıcı | Goroutine |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Başlangıç | 0 | 24.808 | 868 | 7.926 | 669 | 7 | 3 |
| Tur 1 yük sonu | 3.601 | 31.004 | 1.511 | 13.062 | 1.235 | 7 | 3 |
| Tur 1 dinlenme | 3.601 | 31.004 | 986 | 13.062 | 1.235 | 7 | 3 |
| Tur 2 yük sonu | 7.202 | 31.588 | 2.532 | 13.038 | 1.302 | 7 | 3 |
| Tur 2 dinlenme | 7.202 | 31.556 | 1.039 | 13.006 | 1.302 | 7 | 3 |
| Tur 3 yük sonu | 10.803 | 32.504 | 2.767 | 13.630 | 1.368 | 7 | 3 |
| Tur 3 dinlenme | 10.803 | 32.512 | 1.039 | 13.630 | 1.368 | 7 | 3 |
| Kapanış | 10.803 | 32.516 | 1.048 | 13.630 | 1.348 | 6 | 2 |

Başlangıçtan son dinlenmeye RSS 7.704 KiB arttı. Bunun 6.196 KiB’ı ilk turdaydı. Sonraki iki artış 552 ve 956 KiB oldu. İlk ve son dinlenme arasında HeapAlloc 53 KiB, Sys − HeapReleased 568 KiB, glibc uordblks 133 KiB arttı. glibc hblkhd tüm örneklerde sıfırdı. Son iki dinlenmede HeapAlloc aynı kaldı. glibc ölçümü süreç genelini kapsar. Üç tur RSS artışının kaynağını, uzun vadede durup durmayacağını veya bir sızıntıyı belirlemeye yetmez. Testin geçme ölçütleri RSS için eşik içermez.

## glibc bellek karşılaştırması

Linux amd64, glibc 2.44, Go 1.27.5 ve OpenSSL 4.1.1 kullanıldı. [TestPipeAllocationBatches](soak_linux_test.go) aynı test ikilisini üç ayrı süreçte eşzamanlı çalıştırdı. Her süreç aynı dinleyicide dokuz turda 1.200’er oturum açtı. Toplam 32.400 oturum geçti. Her oturumda 32 KiB mesaj doğrulandı. [Tekrar komutları](TESTING.md#linux-üzerinde-bellek-karşılaştırması) karşılaştırmayı sıralı çalıştırır. Aktarım işletim sistemi boruları üzerinden yapıldı. Bu deneyde TCP koşusunun hız sınırı yoktur.

Aşağıdaki değerler 1.200 ve 10.800 oturum sonrası birer saniyelik bekleme ve Go çöp toplama sonrasında alındı. Bellek birimi KiB.

| GOMAXPROCS ve glibc ayarı | İş parçacığı | glibc uordblks | Fark | RSS |
| --- | ---: | ---: | ---: | ---: |
| 24, varsayılan | 15 → 17 | 1.294 → 1.449 | +155 | 29.628 → 31.696 |
| 24, tcache kapalı | 16 → 16 | 776 → 791 | +15 | 30.192 → 30.276 |
| 1, varsayılan | 4 → 4 | 658 → 658 | 0 | 25.976 → 26.452 |

Varsayılan ayarda örneklenen iş parçacığı sayısı 15’ten 16’ya ve 16’dan 17’ye çıktığında uordblks sırasıyla 70 ve 67 KiB yükseldi. İş parçacığı sayısının 16 kaldığı 2–4. turlarda 1.364, 1.355 ve 1.355 KiB ölçüldü. [glibc iş parçacığı önbelleği](https://sourceware.org/glibc/manual/latest/html_node/Memory-Allocation-Tunables.html) kapalıyken 2–9. turların tamamında 791 KiB ölçüldü. Ayrıca 50 ms aralıklı altı kısa turda (süreç başına 606 oturum) ilk ve son dinlenme farkı aynı koşul sırasıyla +239, +31 ve +63 KiB oldu.

Sonuçlar glibc önbelleği ve iş parçacığı sayısının ölçüme katkısını destekliyor. Her bağlantıda sabit miktarda kayıp gösteren bir örüntü yok. Kullanıcının TCP koşusunda iş parçacığı sayısı ölçülmedi. Bu deneyde süreç başına tek uzun tekrar var ve OpenSSL’e özgü tahsisler ayrıştırılmadı. Üretim ayarları değiştirilmedi.

Normal testler, vet ve yarış denetimi geçti. Seçili yaşam döngüsü testleri AddressSanitizer ile sızıntı kontrolü kapalıyken geçti. LeakSanitizer iki denemede de taramayı tamamlayamadı. Ayrıntılı günlük iş parçacıklarına bağlanırken errno 1 ve ardından “Failed suspending threads” bildirdi. Sızıntı taraması açık kalıyor.

## Ara öncesi doğrulama · 26 Aralık 2026

Son geçişte `gofmt` değişiklik bildirmedi. `GOFLAGS=-buildvcs=false` ile derleme, vet, normal testler, kılavuzun güncellik testi ve yarış denetimi geçti. Soket gerektiren testler bu ortamda atlandı. Yukarıdaki gerçek TCP ölçümleri kullanıcının terminalinden geldi. Bu geçişte uygulama kodu değişmedi.

## Tampon değişikliği sonrası TCP

26 Aralık 2026 tarihinde Linux amd64, Intel Core i7-14650HX, Go 1.27.5 ve OpenSSL 4.1.1 ile [devir notlarındaki komut](HANDOFF.md#yeni-oturumda-buradan-başlayın) çalıştırıldı. Üç ayrı süreçte üçer tur geçti. Her aktarımda hedef TLS profili ve alınan toplam bayt sayısı doğrulandı. Hücrelerdeki değerler tur sırasındadır. Eski satırlar [önceki tek sürecin](#tcp-performans-sonuçları) ölçümleridir.

| Süreç | Bağlantı/s | B/op (bağlantı) | allocs/op (bağlantı) |
| --- | --- | --- | --- |
| Eski | 143,1 / 327,6 / 357,6 | 142530 / 140902 / 140955 | 503 / 469 / 469 |
| 1 | 176,0 / 237,5 / 186,8 | 108260 / 107938 / 107901 | 473 / 466 / 466 |
| 2 | 145,3 / 147,0 / 221,8 | 109701 / 108030 / 108026 | 499 / 466 / 466 |
| 3 | 162,8 / 191,7 / 228,2 | 109757 / 107986 / 107874 | 500 / 466 / 466 |

| Süreç | Aktarım (MB/s) | B/op (32 KiB) | allocs/op (32 KiB) |
| --- | --- | --- | --- |
| Eski | 1039,40 / 1027,20 / 926,34 | 32766 / 32779 / 34967 | 2 / 2 / 2 |
| 1 | 2628,46 / 2373,94 / 3576,12 | 1 / 1 / 0 | 0 / 0 / 0 |
| 2 | 2775,54 / 2626,29 / 2179,52 | 0 / 0 / 0 | 0 / 0 / 0 |
| 3 | 2342,56 / 725,67 / 2580,93 | 1 / 3 / 1 | 0 / 0 / 0 |

Üç süreçte de ilk bağlantı turu sonraki ikisinden yavaştı ve daha fazla Go tahsisi bildirdi. İkinci süreçte ilk iki hız birbirine çok yakındı. Dokuz turun ortancası 186,8 bağlantı/s ile eski 327,6 değerinin altında kaldı. Aktarım ortancası 1.027,20 MB/s’den 2.580,93 MB/s’ye çıktı. Hızlar geniş aralıkta değişti. Farklı zamanlarda alınan ölçümler hız farkının nedenini ayırmıyor. Aktarımda Go tahsislerindeki azalma dokuz turda da görüldü. Sayaçlar OpenSSL belleğini kapsamıyor.

## Sürüm hazırlığı kontrolleri

26 Aralık 2026 tarihinde Linux üzerinde aşağıdaki kontroller tamamlandı.

- İlk modül yolu o tarihteki Git origin adresine göre belirlendi. Üç örnek ve Linux yük testinin içe aktarma yolları güncellendi. Kılavuz yeniden üretildi.
- `go build -buildvcs=false ./...` ve `go vet -buildvcs=false ./...` geçti. `EASYTCP_REQUIRE_TCP=1` ile `go test -buildvcs=false -count=1 ./...` ve `go test -buildvcs=false -race -count=1 -timeout 120s ./...` geçti. Kılavuzun güncellik testi de bu koşularda çalıştı.
- [LeakSanitizer komutu](HANDOFF.md#bellek-incelemesi) iş parçacıklarını inceleme izniyle 9,696 saniyede geçti. TestPipeSoak, TestConnectionLifecycle ve TestTerminalErrorReleasesSlot için sızıntı raporlanmadı. Bu kısa boru ve yaşam döngüsü testi uzun TCP koşusundaki RSS artışının nedenini belirlemiyor.
- Go 1.27.5 ve govulncheck v1.9.0 ile yerel `GOFLAGS=-buildvcs=false ./.tools/bin/govulncheck ./...` taraması bulgu bildirmedi. Modülde üçüncü taraf Go bağımlılığı yok. Sistem OpenSSL kitaplığı bu taramanın kapsamı dışında.
- `git status --short`, `git ls-files`, `git ls-files -ci --exclude-standard` ve `git diff --cached` incelendi. İzlenen dosyalarda yerel anahtar, sertifika, ortam dosyası veya yerel araç görülmedi. İzlenen ve yok sayılan dosyaların kesişimi ile sahnelenmiş değişiklikler boştu. Kontrol mevcut çalışma ağacı ve dizinle sınırlı.

## Bağlantı süresinin incelenmesi

26 Aralık 2026, Linux amd64, i7-14650HX, Go 1.27.5, OpenSSL 4.1.1 ve GOMAXPROCS=24. Önceki 327,6 ve 186,8 bağlantı/s ölçümlerinde çekirdek frekansı kaydedilmedi. Bu iki sonucu tampon değişikliğine bağlamak için yeterli kanıt yok.

### Tampon karşılaştırması

Git geçmişinde değişiklik öncesi kaynak bulunmadı. Geçici kopyada yalnızca `stream.receive` içindeki okuma ve BIO_write için sırasıyla `c.input[:]` ve `&c.input[0]` kullanılarak dizi yolu yeniden oluşturuldu. A dizi, B güncel dilim yoludur. Her koşulda `BenchmarkTCPConnectClose` dört kez A-B-B-A sırasında, süreç başına 300 bağlantıyla çalıştı. Aşağıda sekizer süreç ortancası var.

| İzin verilen CPU | A bağlantı/s | B bağlantı/s | A B/op | B B/op | B daha hızlı olan komşu çift |
| --- | ---: | ---: | ---: | ---: | ---: |
| 0–23 | 215,45 | 179,65 | 141899 | 108944,5 | 3/8 |
| 8 ve 10 | 197,05 | 173,95 | 141992,5 | 109093 | 6/8 |

İkinci deneyde geçici bir test ikilisinde iki okuma yolu aynı dinleyici ve sertifikayla CPU 8 üzerinde dönüşümlü çalıştı. Her grup 20 bağlantı içerdi. İlk dört ısınma grubundan sonra 25 A-B-B-A dizisinde grup başına ortalama bağlantı süresinin ortancası A için 1,614 ms, B için 1,524 ms oldu. Süre farkının yönü deneyler arasında değişti. Güncel yolun bağlantı başına yaklaşık 32 KiB Go tahsis avantajı ayrı süreçlerde korundu.

### İşlemci seçimi ve aşamalar

[Yeni ölçüm](TESTING.md#bağlantı-süresini-aşamalara-ayırma) ile güncel kodda CPU 0–23, 8 ve 10, 16 ve 17 kümelerinin her birinde beşer 250 bağlantılık tur çalıştı. Toplam sürenin yaklaşık %93–96’sı istemcinin TLS aşamasında geçti. Bu süre sunucu yanıtını ve zamanlayıcı beklemelerini de içerir.

Ardından aynı ikili tek CPU ve iki CPU koşullarında üç kez A-B-B-A sırasıyla çalıştı. Her satır altı ayrı sürecin ortancalarını gösterir. Süreler ms cinsindendir. Her 50 ms’de izin verilen CPU’ların en yüksek `scaling_cur_freq` değeri örneklendi ve süreç başına ortancası alındı. Bu, işlem sırasında gerçekleşen saat hızının yaklaşık göstergesidir.

| CPU | Frekans (GHz) | TCP | TLS | Accept | Kapanış | Toplam |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 8 | 3,44 | 0,072 | 1,784 | 0,041 | 0,084 | 1,991 |
| 8 ve 10 | 0,95 | 0,124 | 3,792 | 0,082 | 0,101 | 4,096 |

```sh
d=$(mktemp -d)
go test -buildvcs=false -c -o "$d/phases" .
for cycle in 1 2 3; do
  for cpus in 8 8,10 8,10 8; do
    echo "$cpus"
    GOMAXPROCS=24 EASYTCP_REQUIRE_TCP=1 taskset -c "$cpus" "$d/phases" -test.run '^$' -test.bench '^BenchmarkConnectionPhases$' -test.benchtime=300x || exit 1
  done
done
```

Komut süreleri ölçer. Frekans harici örneklendi. CPU numaraları bu makineye özgüdür. Aynı kodla iki katı aşan süre farkı görüldü. İşlemci frekansı ve zamanlama koşulları güçlü bir olası açıklama sunuyor. Çekirdek seçimi ikisini birlikte etkilediğinden katkıları ayrılamıyor. Seri yerel bağlantı testi eşzamanlı sunucu kapasitesini ölçmez. Üretim ayarları ve TLS kodu değiştirilmedi.

Derleme, vet, biçim kontrolü, gerçek TCP zorunlu normal testler ve yarış denetimi geçti. Yeni benchmark ayrıca yarış denetimiyle 20 bağlantıda geçti.

## Eğitim örnekleri

Beş program `go build -buildvcs=false -o "$demo/" ./examples/...` ile geçici dizine derlendi. Bir günlük yerel sertifikayla ayrı süreçler arasında gerçek TCP kullanıldı.

- Ham akış ve ping etkin mesaj örnekleri `Merhaba EasyTcp!` döndürdü.
- `./chat -listen -addr 127.0.0.1:0` ile açılan eşe ikinci süreç yazdırılan adresle bağlandı. İki yönde “merhaba” ve “hi” doğrulandı. Dinleyen eşin /quit komutuyla iki süreç de başarıyla çıktı. İki ayrı fiziksel bilgisayar denenmedi.
- Hesap makinesi geçici portta 8 + 4, −3 − 5, 6 × 7 ve 7 / 2 için sırasıyla 12, −8, 42 ve 3.5 döndürdü. Sıfıra bölme ve tanımsız işlem hatalarından sonra 1 + 9 için 10 döndürdü.
- `go build -buildvcs=false ./...`, `go vet -buildvcs=false ./...` ve `gofmt -l *.go examples internal` sorunsuz tamamlandı. `EASYTCP_REQUIRE_TCP=1` ile normal ve yarış denetimli testler geçti. Yeni testler satır sınırını, terminal kontrol karakterlerini, sohbet kapanışını, sayı ve işlem hatalarını denetler.
- `go run -buildvcs=false ./internal/guide` ile iki sayfa üretildi. `TestPublishedGuide` dil, örnek kaynakları, dahili bağlantılar ve güncelliği denetledi. Firefox ile yerel önizleme yapıldı. GitHub Pages yayını kullanıcıya ait.

## Kılavuz arayüzü

TypeScript 5.9.3 ile `tsc -p internal/guide` ve `tsc -p internal/guide --noEmit` geçti. Go aracı kaynak kodlarını HTML için kaçışlayıp renklendiriyor. `TestHighlightPreservesCodeAndEscapesMarkup` işaretlemenin metni değiştirmediğini ve kaynak içindeki HTML etiketlerinin çalıştırılabilir işaretlemeye dönüşmediğini denetliyor. Derleme, vet ve iki dilde kılavuz testleri geçti.

Yerel Firefox önizlemelerinde İngilizce masaüstü (1440 × 990) ve Türkçe mobil (390 × 890) görünüm kontrol edildi. Geçici tarayıcı testinde iki dilde Ctrl+K, DialMessages araması, Enter ile geçiş, sonuçsuz arama, mobil menü, etkin bölüm ve dil bağlantıları doğrulandı. Kopyalama testinde sistem panosu yerine bir test işlevi gönderilen metni kontrol etti. Canlı GitHub Pages ortamı denenmedi.

## Açık işler

En düşük Go sürümünün CI doğrulaması, üç işletim sistemindeki CI sonuçları, CI güvenlik taraması, çalışma anındaki OpenSSL sürümünün üretici duyurularıyla karşılaştırılması ve bağımsız güvenlik incelemesi bekleniyor.
