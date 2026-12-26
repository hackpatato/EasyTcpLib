# EasyTcp geliştirme ve devir notları

## English handoff

The latest work adds direct TCP chat, a server-side calculator, a connection timing benchmark and a bilingual guide. Go renders the examples and highlights their source. TypeScript handles search, navigation and copying. The bilingual README shares one set of demo commands. Detailed benchmark and memory test instructions live in [TESTING.md](TESTING.md). Local checks passed within the scope described in [REPORT.md](REPORT.md). The four release checks in [quests.md](quests.md) remain open.

The publication source is `docs/`. The owner will publish the site. Run `go run -buildvcs=false ./internal/guide` after editing examples or the bilingual template. After editing the TypeScript UI, run `tsc -p internal/guide` (TypeScript 5.9.3). Verify both generated pages with `go test -buildvcs=false ./internal/guide`. Keep the private key outside the repository. See the [quick start](README.md#quick-start), [test report](REPORT.md) and [open release checks](quests.md).

EasyTcp, Go uygulamalarının TLS üzerinden TCP bağlantısı kurmasını kolaylaştırır. Uygulama sertifikayı, güven köklerini ve hedefi seçer. Anahtar anlaşması ve kayıt şifrelemesi TLS katmanında kalır. Proje prototip aşamasındadır.

## Son devir · 26 Aralık 2026

### Yeni oturumda buradan başlayın

[Görev listesinde](quests.md) 60 tamamlanmış, 4 açık madde var. [Son yerel kontroller](REPORT.md#sürüm-hazırlığı-kontrolleri) gerçek TCP zorunluyken geçti. `origin` adresi `https://github.com/hackpatato/EasyTcpLib.git` olarak güncellendi ve GitHub bağlantısı doğrulandı. Yayından sonra Pages bağlantılarını kontrol edin. Commit veya yayın yapılmadı.

1. Önce yeni kod için Linux, macOS ve Windows CI çıktılarını, en düşük Go sürümünü ve CI güvenlik taramasını doğrulayın. Yerel govulncheck bulgu bildirmedi. OpenSSL duyuruları ve bağımsız güvenlik incelemesi açık.
2. [Bağlantı süresi incelemesi](REPORT.md#bağlantı-süresinin-incelenmesi) tamamlandı. Aynı ikiliyle çekirdek seçimine göre 1,991 ve 4,096 ms ölçüldü. Tampon değişikliğine bağlı tutarlı bir yavaşlama bulunmadı. İleride [aşama ölçümünü](TESTING.md#bağlantı-süresini-aşamalara-ayırma) kullanın ve işlemci frekansını kaydedin. Üretim ayarları değişmedi.
3. Kullanıcı GitHub Pages yayınını kendisi yapacak. Kılavuzu TypeScript, Go, HTML ve CSS ile sürdürün.

### Bu oturumda neler değişti?

| Alan | Değişiklik ve ilgili dosyalar |
| --- | --- |
| Go modülü | [go.mod](go.mod) ve içe aktarma yollarındaki yazım hatası düzeltildi. Test değişkenleri artık `EASYTCP_` ile başlıyor. Modül yolu `github.com/hackpatato/EasyTcpLib`, paket adı `easytcp`. |
| Performans | [BenchmarkConnectionPhases](benchmark_test.go) TCP kurulumu, istemcinin TLS görüşmesi, sunucuda kabul ve iki ucun kapanışını ayrı ölçüyor. [Dokuz TCP aktarım turunda](REPORT.md#tampon-değişikliği-sonrası-tcp) 32 KiB yazma başına 0 allocs/op raporlandı. Bu sayaç OpenSSL belleğini kapsamıyor. |
| Sohbet | [examples/chat](examples/chat/main.go) iki eş arasında doğrudan çalışıyor. Biri `./chat -listen`, diğeri `./chat` çalıştırıyor. Boş mesaj oturumu sonlandırıyor. Dinleyen eş, bağlanan kullanıcının kimliğini doğrulamıyor. |
| Hesap makinesi | [examples/calculator](examples/calculator/main.go) her bağlantıda bir ifade alıyor. `./calculator -server` hesabı yapıyor, `./calculator 6 '*' 7` istemcisi `OK 42` yanıtını yazdırıyor. İki örnek de [demo.Dial](examples/internal/demo/client.go) ile açık sertifikayı yüklüyor. |
| Kılavuz | [Go şablonu](internal/guide/index.html) iki dili aynı kaynaktan üretiyor. [Renklendirici](internal/guide/highlight.go) Go kodunu HTML için kaçışlıyor. [TypeScript](internal/guide/guide.ts) aramayı, kopyalamayı, etkin bölümü ve dil değiştirirken aynı bölümde kalmayı yönetiyor. |
| Tasarım | [CSS](docs/guide.css), [logo](docs/mark.svg) ve [TLS çizimi](docs/stack.svg) yenilendi. Kullanıcının seçtiği ana renkler `#6A0C0C`, `#A80000`, `#4B0082`, `#1F1F1F` ve `#E5E5E5`. |
| Belgeler | [README](README.md) iki dilde kısa bir giriş ve ortak deneme komutları içeriyor. Performans, yük ve bellek testlerinin komutları [TESTING.md](TESTING.md) dosyasına taşındı. [AGENTS.md](AGENTS.md) derleme adımlarını, [REPORT.md](REPORT.md) ölçümleri ve test kapsamını, [quests.md](quests.md) açık işleri kaydediyor. |

### Doğrulama ve yayın öncesi kontrol

- Linux üzerinde derleme, vet, normal testler ve yarış denetimi geçti. [Beş örnek](REPORT.md#eğitim-örnekleri) aynı bilgisayardaki ayrı süreçler arasında gerçek TCP ile çalıştı. İki fiziksel makine arasında deneme yapılmadı.
- [Arayüz testlerinde](REPORT.md#kılavuz-arayüzü) TypeScript tip denetimi, Go kılavuz testleri ve yerel Firefox kontrolleri geçti. Kopyalanan metin test işleviyle denetlendi. Sistem panosu ve canlı Pages adresleri doğrulanmadı.
- Ad düzeltmesi sırasında son commit `d02fdfe` idi. Yeni oturumda `git status --short -uall` ile güncel durumu kontrol edin. `git diff` tek başına izlenmeyen dosyaları göstermez.
- [Kılavuzun yeniden üretilmesi ve Pages yayını](#kullanım-kılavuzu-ve-github-pages) bölümünde kaynaklar ve çıktılar listeleniyor. Siteyi kullanıcı yayımlayacak.

### TCP ölçümünü tekrarlama

Depo kökünde çalıştırın.

```sh
for process in 1 2 3; do
  echo "TCP benchmark process $process"
  EASYTCP_REQUIRE_TCP=1 go test -buildvcs=false -run '^$' -bench '^BenchmarkTCP' -benchmem -benchtime=1s -count=3 -timeout 90s . || break
done
```

### Bellek incelemesi

[Deney sonuçları](REPORT.md#glibc-bellek-karşılaştırması) ve [tekrar komutları](TESTING.md#linux-üzerinde-bellek-karşılaştırması) kaydedildi. [Linux testine](soak_linux_test.go) /proc/self/task üzerinden iş parçacığı sayısı ve isteğe bağlı TestPipeAllocationBatches eklendi. Üretim kodu değişmedi. 3 × 10.800 boru oturumu geçti. İlk ve son dinlenmede glibc farkı varsayılanda +155 KiB, tcache kapalıyken +15 KiB, GOMAXPROCS=1 ile 0 KiB oldu. Yaklaşık 67 KiB sıçramalar yeni iş parçacıklarıyla çakıştı. Bu, önceki TCP sonucuna olası bir açıklamadır. TCP çıktısında threads yoktu.

**LeakSanitizer tamamlandı.** Önceki kısıtlı ortamda iş parçacığı incelemesi engellenmişti. İzinli Linux koşusunda [seçili testler](REPORT.md#sürüm-hazırlığı-kontrolleri) sızıntı bildirmeden geçti. Üretimde tcache veya Go paralelliğini değiştirmeyin. Gelecek TCP kayıtlarında idle satırlarındaki threads ve glibcUsedKiB değerlerini birlikte inceleyin.

```sh
ASAN_OPTIONS=detect_leaks=1 EASYTCP_PIPE_SOAK=2s EASYTCP_SOAK_CYCLES=3 go test -buildvcs=false -asan -count=1 -timeout 90s -run '^(TestPipeSoak|TestConnectionLifecycle|TestTerminalErrorReleasesSlot)$' .
```

**İki gerçek TCP yük testi de tamamlandı.** Kullanıcının [üç turlu koşusu](REPORT.md#üç-turlu-gerçek-tcp-testi) 570,05 saniyede 10.803 oturumla geçti. Dinlenme örneklerinde 7 tanıtıcı ve 3 goroutine sabit kaldı. İlk ve son dinlenme arasında RSS +1.508 KiB, HeapAlloc +53 KiB, Sys − HeapReleased +568 KiB, glibc uordblks +133 KiB değişti. Son iki dinlenmede HeapAlloc 1.039 KiB idi. Bellek artışının kesin nedeni belirlenemedi. Bu verilerle OpenSSL’e özgü sızıntı tanısı konamaz.

### Yük testlerinin uygulama notları

- [soak_linux_test.go](soak_linux_test.go) içinde `EASYTCP_SOAK_CYCLES` eklendi. Varsayılan tek tur davranışı korunuyor. Birden fazla turda aynı süreç, TLS dinleyicisi ve sertifika kullanılıyor. Her oturum yeni bağlantı kuruyor. `TestSoakPlan` tur sayısını, süre hesabını ve hatalı girdileri sınar.
- [internal/soakmem](internal/soakmem/allocator_linux.go) sadece Linux yük testlerinden çağrılır. Üretim bağlantı kodu ve TLS ayarları değişmedi. Go modül adı değişirse testin `github.com/hackpatato/EasyTcpLib/internal/soakmem` içe aktarma yolunu da güncelleyin.
- [CI](.github/workflows/test.yml), [Test komutları](TESTING.md#aynı-süreçte-yük-ve-dinlenme), kılavuz şablonu ve üretilen HTML güncellendi. Derleme, vet, normal testler, üç turlu race ve kılavuz testi geçti. CI sözdizimi denetlendi. GitHub üzerinde çalıştırıldığı doğrulanmadı.
- [Yerel boru koşusu](REPORT.md#tekrarlı-yük-ve-dinlenme) 603 oturumla geçti. İlk ve üçüncü dinlenme arasında RSS +492 KiB, HeapAlloc +2 KiB ve glibc uordblks +100 KiB değişti. Dinlenme örneklerinde 6 tanıtıcı ve 3 goroutine görüldü.

RSS, Go ve glibc değerlerini ayrı değerlendirin. glibc sayaçlarında -1 destek olmadığını gösterir. Sırf RSS arttığı için TLS kodunu değiştirmeyin.

### Önceki ölçümler

- Kullanıcının Linux terminalinde [üç gerçek TCP testi](REPORT.md#yerel-tcp-doğrulaması) geçti. [İlk ölçümlerin](REPORT.md#tcp-performans-sonuçları) ortancaları 327,6 bağlantı/s ve 1.027,20 MB/s idi. İlk bağlantı turu daha yavaştı. [Sonraki karşılaştırmada](REPORT.md#bağlantı-süresinin-incelenmesi) işlemci koşullarının etkisi incelendi.
- Bu ölçümden sonra [OpenSSL okuma yolunda](openssl.go) aynı tamponu dilim olarak geçmeye başladık. [Bellek içi profilde](REPORT.md#aktarım-tahsislerinin-incelenmesi) 32 KiB yazma başına raporlanan tahsis 4’ten 0’a indi. [TCP karşılaştırması](REPORT.md#tampon-değişikliği-sonrası-tcp) tamamlandı. Linux CI artık üç ayrı süreçte üçer tekrar yapar.
- [Genişletilmiş testte](REPORT.md#genişletilmiş-kaynak-testi) 1.000 bağlantı ve 1.000 iptal boyunca on örnek sabit kaldı. `Stats.AcceptTimeouts` TLS tamamlandığı halde uygulamanın süresinde teslim almadığı oturumları sayar. [TestAcceptTimeoutReleasesCapacity](listener_test.go) kapasitenin geri geldiğini doğrular.

### Linux yük testi

[30 saniyelik boru testi](REPORT.md#linux-yük-testi) 601 oturumu tamamladı. Yük sonrası açık tanıtıcılar ve goroutine sayısı başlangıca döndü. RSS 3.348 KiB yüksek kaldı.

[Kullanıcının 10 dakikalık TCP testi](REPORT.md#gerçek-tcp-yük-testi) 12.001 oturumla geçti. Yük sonrası tanıtıcı ve goroutine sayıları başlangıca döndü. RSS 6,80 MiB yüksek kaldı. Ardından aynı süreçte tekrarlanan yük ve bekleme dönemleri yukarıda raporlandı. Tek koşu artışın kaynağını göstermiyor.

GitHub Actions üzerinde **Go checks** otomatik Linux koşusunda üç kez 3 saniye yük uygular. Elle başlatıldığında ek olarak üç kez 3 dakika yük ve her turda 10 saniye dinlenme çalıştırır.

## Kullanım kılavuzu ve GitHub Pages

[TypeScript arayüzünü](internal/guide/guide.ts) değiştirdiğinde `tsc -p internal/guide` ile [guide.js](docs/guide.js) dosyasını üret. TypeScript 5.9.3 kullanıldı. Go kütüphanesini derlemek veya hazır sayfaları yayımlamak için TypeScript gerekmez. [Tasarım ve arayüz testleri](REPORT.md#kılavuz-arayüzü) raporda yer alır.

[HTML şablonu](internal/guide/index.html) ve [CSS](docs/guide.css) kılavuzun kaynaklarıdır. [Go aracı](internal/guide/main.go) beş programı ve ortak sertifika yardımcısını doğrudan kaynak dosyalarından alır. Örnek veya şablon değiştiğinde depo kökünden çalıştırın.

```sh
go run -buildvcs=false ./internal/guide
go test -buildvcs=false -count=1 ./internal/guide
```

[İngilizce ana sayfa](docs/index.html), [Türkçe sayfa](docs/tr.html), CSS, guide.js ve iki SVG birlikte depoya eklenmeli. Üretilen HTML’yi elle düzenlemeyin. Dil seçimi statik bağlantılarla çalışır. [Sohbet](examples/chat/main.go) ve [hesap makinesi](examples/calculator/main.go) dahil tüm programlar yerel TCP üzerinde denendi. [Eğitim örnekleri raporu](REPORT.md#eğitim-örnekleri) sonuçları ve sınırları içerir.

[GitHub Pages ayarlarında](https://docs.github.com/en/pages/getting-started-with-github-pages/configuring-a-publishing-source-for-your-github-pages-site) **Settings → Pages → Deploy from a branch** seçip yayın dalını ve **/docs** klasörünü kaydedin. Site statik HTML, CSS, SVG ve JavaScript sunar. Go örnekleri okuyucunun bilgisayarında çalışır. Yayın yapılmadı.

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
EASYTCP_REQUIRE_TCP=1 go test -buildvcs=false -count=1 -v -timeout 45s -run '^TestTCP' .
```

Son komut gerçek soket izni gerektirir. `net.Pipe` ve iki süreç arasındaki boru testleri TCP doğrulamasından ayrı değerlendirilir. Mesaj biçimi değişirse [CI](.github/workflows/test.yml) içindeki iki fuzz hedefini de çalıştırın. Yeni bir hatayı önce testle gösterin, düzeltmeden sonra aynı testi ve yarış denetimini tekrarlayın.

## GitHub ve sürüm hazırlığı

- Modül yolu `github.com/hackpatato/EasyTcpLib`, paket adı `easytcp`. [Git kontrolü](REPORT.md#sürüm-hazırlığı-kontrolleri) tamamlandı. Yayın öncesinde yeni değişiklikleri de kontrol edin.
- `git status --short`, `git ls-files -ci --exclude-standard` ve `git diff --cached` çıktılarını inceleyin. İkinci komut, izlenen dosyalar arasında sonradan yok sayılanları gösterir. `.gitignore` önceki commit’leri temizlemez.
- Gerçek anahtar, sertifika, ortam dosyası veya yerel araç eklemeyin. Test kimliklerini `identity` yardımcısıyla geçici dizinde üretin.
- [Yerel TCP testleri](REPORT.md#yerel-tcp-doğrulaması) geçti. Üç işletim sistemindeki CI sonuçlarını kontrol edin ve bağımsız güvenlik incelemesini tamamlayın. Go bağımlılıkları ve çalışma anındaki OpenSSL sürümü ayrı denetlenir.
- Her değişiklikte ilgili testleri ve kalan sınırlamaları [REPORT.md](REPORT.md) içinde kaydedin. Tamamlanan göreve kanıt bağlantısı ekleyin. Mimari kararlar değişirse bu dosyayı güncelleyin.
