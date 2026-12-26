# EaysTcp geliştirme ve devir notları

EaysTcp, Go uygulamalarının TLS üzerinden TCP bağlantısı kurmasını kolaylaştırır. Uygulama sertifikayı, güven köklerini ve hedefi seçer. Anahtar anlaşması ve kayıt şifrelemesi TLS katmanında kalır. Proje prototip aşamasındadır.

## Son devir · 26 Aralık 2026

### Yeni oturumda buradan başlayın

[Görev listesinde](quests.md) bu devir itibarıyla 53 tamamlanmış, 8 açık madde var. [Test raporu](REPORT.md) ölçümlerin kaynağını, [AGENTS.md](AGENTS.md) araç zincirini ve [README](README.md) kurulumu açıklar.

1. **İlk iş, tampon değişikliği sonrası TCP performansını doğrulamak.** Önce yeni kullanıcı mesajlarında ve varsa Linux CI çıktısında `BenchmarkTCPConnectClose` ve `BenchmarkTCPTransfer` sonuçlarını arayın. Eski sonuçlar değişiklikten önce alındı. Üç ayrı süreçte ilk turu sonraki iki turla karşılaştırın. Her süreç için MB/s, B/op ve allocs/op değerlerini [eski ölçümlerle](REPORT.md#tcp-performans-sonuçları) birlikte raporlayın.
2. **Bellek incelemesinde açık kalan kontrol LeakSanitizer.** Aşağıda komut ve önceki ortam hatası var. Kullanıcının tek ve üç turlu TCP yük testleri tamamlandı. Bu uzun testleri yeniden istemeye gerek yok.
3. **Sürüm hazırlığı bekliyor.** En düşük Go sürümü, Linux/macOS/Windows CI sonuçları, güncel güvenlik taraması, bağımsız inceleme, kalıcı modül yolu ve Git dosya kontrolü açık. Kullanıcı GitHub Pages yayınını kendisi yapacak. Kılavuzu HTML, CSS ve Go ile sürdürün.

Bu oturumda Git depo bilgileri okunamadı. Commit veya yayın yapılmadı. Yeni oturumda çalışma ağacını kontrol edin. Soket izni varsa eksik performans ölçümü için depo kökünde çalıştırın.

```sh
for process in 1 2 3; do
  echo "TCP benchmark process $process"
  EAYSTCP_REQUIRE_TCP=1 go test -buildvcs=false -run '^$' -bench '^BenchmarkTCP' -benchmem -benchtime=1s -count=3 -timeout 90s . || break
done
```

### Bellek incelemesi

[Deney sonuçları](REPORT.md#glibc-bellek-karşılaştırması) ve [tekrar komutları](README.md#linux-üzerinde-bellek-karşılaştırması) kaydedildi. [Linux testine](soak_linux_test.go) /proc/self/task üzerinden iş parçacığı sayısı ve isteğe bağlı TestPipeAllocationBatches eklendi. Üretim kodu değişmedi. 3 × 10.800 boru oturumu geçti. İlk ve son dinlenmede glibc farkı varsayılanda +155 KiB, tcache kapalıyken +15 KiB, GOMAXPROCS=1 ile 0 KiB oldu. Yaklaşık 67 KiB sıçramalar yeni iş parçacıklarıyla çakıştı. Bu, önceki TCP sonucuna olası bir açıklamadır. TCP çıktısında threads yoktu.

**Sıradaki bellek kontrolü** — İş parçacığı incelemesine izin veren Linux ortamında aşağıdaki komutla LeakSanitizer sonucunu kaydedin. Yerel denemede test gövdesi geçti ancak tarayıcı iş parçacıklarını askıya alamadı (errno 1). Bu koşuyu başarılı saymayın. Üretimde tcache veya Go paralelliğini değiştirmeyin. Gelecek TCP kayıtlarında idle satırlarındaki threads ve glibcUsedKiB değerlerini birlikte inceleyin.

```sh
ASAN_OPTIONS=detect_leaks=1 EAYSTCP_PIPE_SOAK=2s EAYSTCP_SOAK_CYCLES=3 go test -buildvcs=false -asan -count=1 -timeout 90s -run '^(TestPipeSoak|TestConnectionLifecycle|TestTerminalErrorReleasesSlot)$' .
```

**İki gerçek TCP yük testi de tamamlandı.** Kullanıcının [üç turlu koşusu](REPORT.md#üç-turlu-gerçek-tcp-testi) 570,05 saniyede 10.803 oturumla geçti. Dinlenme örneklerinde 7 tanıtıcı ve 3 goroutine sabit kaldı. İlk ve son dinlenme arasında RSS +1.508 KiB, HeapAlloc +53 KiB, Sys − HeapReleased +568 KiB, glibc uordblks +133 KiB değişti. Son iki dinlenmede HeapAlloc 1.039 KiB idi. Bellek artışının kesin nedeni belirlenemedi. Bu verilerle OpenSSL’e özgü sızıntı tanısı konamaz.

### Yük testlerinin uygulama notları

- [soak_linux_test.go](soak_linux_test.go) içinde `EAYSTCP_SOAK_CYCLES` eklendi. Varsayılan tek tur davranışı korunuyor. Birden fazla turda aynı süreç, TLS dinleyicisi ve sertifika kullanılıyor. Her oturum yeni bağlantı kuruyor. `TestSoakPlan` tur sayısını, süre hesabını ve hatalı girdileri sınar.
- [internal/soakmem](internal/soakmem/allocator_linux.go) sadece Linux yük testlerinden çağrılır. Üretim bağlantı kodu ve TLS ayarları değişmedi. Go modül adı değişirse testin `eaystcp/internal/soakmem` içe aktarma yolunu da güncelleyin.
- [CI](.github/workflows/test.yml), [README](README.md#aynı-süreçte-yük-ve-dinlenme), kılavuz şablonu ve üretilen HTML güncellendi. Derleme, vet, normal testler, üç turlu race ve kılavuz testi geçti. CI sözdizimi denetlendi. GitHub üzerinde çalıştırıldığı doğrulanmadı.
- [Yerel boru koşusu](REPORT.md#tekrarlı-yük-ve-dinlenme) 603 oturumla geçti. İlk ve üçüncü dinlenme arasında RSS +492 KiB, HeapAlloc +2 KiB ve glibc uordblks +100 KiB değişti. Dinlenme örneklerinde 6 tanıtıcı ve 3 goroutine görüldü.

RSS, Go ve glibc değerlerini ayrı değerlendirin. glibc sayaçlarında -1 destek olmadığını gösterir. Sırf RSS arttığı için TLS kodunu değiştirmeyin.

### Önceki ölçümler

- Kullanıcının Linux terminalinde [üç gerçek TCP testi](REPORT.md#yerel-tcp-doğrulaması) geçti. [İlk ölçümlerin](REPORT.md#tcp-performans-sonuçları) ortancaları 327,6 bağlantı/s ve 1.027,20 MB/s idi. İlk bağlantı turu daha yavaştı. Nedenini belirlemek için aynı makinede yeni süreçlerin ilk turları ile sonraki turları ayrı kaydedin.
- Bu ölçümden sonra [OpenSSL okuma yolunda](openssl.go) aynı tamponu dilim olarak geçmeye başladık. [Bellek içi profilde](REPORT.md#aktarım-tahsislerinin-incelenmesi) 32 KiB yazma başına raporlanan tahsis 4’ten 0’a indi. Ayrı bir görev [TCP ölçümünü](README.md#yerel-tcp-performansı) tekrar edip özellikle B/op ve allocs/op değerlerini eski sonuçlarla karşılaştırmak. Linux CI artık üç ayrı süreçte üçer tekrar yapar.
- [Genişletilmiş testte](REPORT.md#genişletilmiş-kaynak-testi) 1.000 bağlantı ve 1.000 iptal boyunca on örnek sabit kaldı. `Stats.AcceptTimeouts` TLS tamamlandığı halde uygulamanın süresinde teslim almadığı oturumları sayar. [TestAcceptTimeoutReleasesCapacity](listener_test.go) kapasitenin geri geldiğini doğrular.

### Linux yük testi

[30 saniyelik boru testi](REPORT.md#linux-yük-testi) 601 oturumu tamamladı. Yük sonrası açık tanıtıcılar ve goroutine sayısı başlangıca döndü. RSS 3.348 KiB yüksek kaldı.

[Kullanıcının 10 dakikalık TCP testi](REPORT.md#gerçek-tcp-yük-testi) 12.001 oturumla geçti. Yük sonrası tanıtıcı ve goroutine sayıları başlangıca döndü. RSS 6,80 MiB yüksek kaldı. Ardından aynı süreçte tekrarlanan yük ve bekleme dönemleri yukarıda raporlandı. Tek koşu artışın kaynağını göstermiyor.

GitHub Actions üzerinde **Go checks** otomatik Linux koşusunda üç kez 3 saniye yük uygular. Elle başlatıldığında ek olarak üç kez 3 dakika yük ve her turda 10 saniye dinlenme çalıştırır.

## Kullanım kılavuzu ve GitHub Pages

[HTML şablonu](internal/guide/index.html) ve [CSS](docs/guide.css) kılavuzun kaynaklarıdır. [Go aracı](internal/guide/main.go) üç örneği doğrudan kaynak dosyalarından alır. Örnek veya şablon değiştiğinde depo kökünden çalıştırın.

```sh
go run -buildvcs=false ./internal/guide
go test -buildvcs=false -count=1 ./internal/guide
```

[Üretilen HTML](docs/index.html) ve CSS birlikte depoya eklenmeli. HTML çıktısını elle düzenlemeyin. Yerel önizleme için dosyayı tarayıcıda açın. Yayın öncesinde dar ve geniş ekranlarda menüyü, kod kaydırmayı ve açılır örnekleri kontrol edin. Bu ortamda Firefox açılamadı.

[GitHub Pages ayarlarında](https://docs.github.com/en/pages/getting-started-with-github-pages/configuring-a-publishing-source-for-your-github-pages-site) **Settings → Pages → Deploy from a branch** seçip yayın dalını ve **/docs** klasörünü kaydedin. Site yalnızca HTML ve CSS sunar. Go örnekleri okuyucunun bilgisayarında çalışır. Yayın yapılmadı.

## Mimari kararlar

| Dosya | Görevi ve korunacak davranış |
| --- | --- |
| [tls.go](tls.go) | İstemci, Go TLS ile sertifika zincirini, hedef adını ve anlaşılan profili doğrular. Özel kök havuzu sistem köklerinin yerini alır. |
| [openssl.go](openssl.go) | Sunucu cgo ve OpenSSL kullanır. Go'nun TLS 1.3 ayarları istenen şifre takımını seçtiremediği için sunucu yalnızca hedef profili sunar. |
| [listener.go](listener.go) | Eşzamanlı el sıkışmalarını sınırlar. Teslim edilmiş bağlantıların sahipliği uygulamadadır. `Close` kabulü durdurur. `Shutdown` etkin bağlantıları bekler. |
| [message.go](message.go) | İsteğe bağlı mesajlar için uzunluğu bellek ayırmadan denetler. Gönderimleri sıraya alır ve dinleyicinin ortak bayt bütçesini korur. |
| [ping.go](ping.go) | İki uç da izin verirse tek okuyucu sabit uzunluklu kontrol mesajlarını işler. Ham akışa kontrol baytı yazılmaz. |

Her iki uç TLS 1.3, `SecP384r1MLKEM1024` ve `TLS_AES_256_GCM_SHA384` gerektirir. Uyuşmazlıkta bağlantı kapanır. Sertifika doğrulamasını kapatmayın. Sunucu istemci kimliğini doğrulamaz.

## Kapanış ve kaynak yönetimi

`Shutdown` artık el sıkışması çalışanları çıktıktan, OpenSSL bağlamı serbest bırakıldıktan ve bekleyen ve etkin bağlantılar temizlendikten sonra başarı döndürür. [TestShutdownWaitsForHandshake](listener_test.go) kesilen bir okuma işlemini kontrollü olarak bekletir ve süre dolunca tekrar çağrılabilen kapanışı sınar.

Beklenmeyen akış sonu veya başarısız yazma, TLS taşımasını kapatmasına rağmen dinleyicinin etkin bağlantı sayısını yüksek bırakıyordu. Artık `stream.Close` kayıtlı temizleme işlevini bir kez çalıştırıyor. Böylece kapasite geri dönüyor ve `Shutdown` kapalı bir bağlantıyı beklemiyor. Geçici okuma zaman aşımında bağlantı korunuyor. [TestTerminalErrorReleasesSlot](lifecycle_test.go) bu ayrımı tek bağlantı sınırıyla sınar.

## Değişikliği doğrulama

Go 1.27, cgo, C derleyicisi, pkg-config ve hibrit grubu destekleyen OpenSSL gerekir. Depo kökünde çalıştırın.

```sh
go version
pkg-config --modversion openssl
gofmt -l *.go examples internal
go build -buildvcs=false ./...
go vet -buildvcs=false ./...
go test -buildvcs=false -count=1 ./...
go test -buildvcs=false -race -count=1 -timeout 120s ./...
GOMAXPROCS=2 go test -buildvcs=false -count=1 -memprofilerate=1 -timeout 60s -v -run '^TestConnectionLifecycle$' .
EAYSTCP_REQUIRE_TCP=1 go test -buildvcs=false -count=1 -v -timeout 45s -run '^TestTCP' .
```

Son komut gerçek soket izni gerektirir. `net.Pipe` ve iki süreç arasındaki boru testleri TCP doğrulamasından ayrı değerlendirilir. Mesaj biçimi değişirse [CI](.github/workflows/test.yml) içindeki iki fuzz hedefini de çalıştırın. Yeni bir hatayı önce testle gösterin, düzeltmeden sonra aynı testi ve yarış denetimini tekrarlayın.

## GitHub ve sürüm hazırlığı

- Modül adı geçici olarak `eaystcp`. GitHub sahibi ve depo yolu kesinleşince `go.mod` ile üç örneğin ve `soak_linux_test.go` dosyasının içe aktarma yollarını birlikte güncelleyin. Kılavuzu yeniden üretin.
- `git status --short`, `git ls-files -ci --exclude-standard` ve `git diff --cached` çıktılarını inceleyin. İkinci komut, izlenen dosyalar arasında sonradan yok sayılanları gösterir. `.gitignore` önceki commit’leri temizlemez.
- Gerçek anahtar, sertifika, ortam dosyası veya yerel araç eklemeyin. Test kimliklerini `identity` yardımcısıyla geçici dizinde üretin.
- [Yerel TCP testleri](REPORT.md#yerel-tcp-doğrulaması) geçti. Üç işletim sistemindeki CI sonuçlarını kontrol edin ve bağımsız güvenlik incelemesini tamamlayın. Go bağımlılıkları ve çalışma anındaki OpenSSL sürümü ayrı denetlenir.
- Her değişiklikte ilgili testleri ve kalan sınırlamaları [REPORT.md](REPORT.md) içinde kaydedin. Tamamlanan göreve kanıt bağlantısı ekleyin. Mimari kararlar değişirse bu dosyayı güncelleyin.
