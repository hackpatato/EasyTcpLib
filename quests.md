# EaysTcp görev planı

## English overview

The [English guide](docs/index.html) includes the public API, direct chat and a TCP calculator. See [verification results](REPORT.md) for local evidence. The four open release tasks are minimum Go version validation, Linux/macOS/Windows CI results, CI vulnerability checks including separate OpenSSL review, and an independent security assessment. The detailed checklist below tracks each item in Turkish.

EaysTcp, Go uygulamalarında güvenli TCP bağlantıları kurmayı ve yönetmeyi kolaylaştırır. Geliştirici sunucu kimliğini ve güven kaynağını belirtir. TLS uygulaması anahtar anlaşmasını, şifrelemeyi ve bütünlük denetimini yürütür.

İlk sürümde önce 1. bölümdeki uyumluluk denemesini tamamla. Ham akış API’si tek başına kullanılabilsin. Mesajlaşma veya canlılık kontrolü eklenirse ilgili güvenlik testleri de aynı sürümde geçsin. Her görevi doğrulama sonucu veya test bağlantısıyla kapat.

## 1. Güvenlik gereksinimlerini doğrula

- [x] TLS 1.3, hibrit `SecP384r1MLKEM1024` ve `TLS_AES_256_GCM_SHA384` profilini iki uçta da zorunlu tut. Uyum sağlanamazsa bağlantıyı kapat. Düz metne veya başka algoritmalara geri dönme. [TestHandshake](tls_test.go)
- [x] İki yerel Go uygulaması arasında bu profille çift yönlü veri aktarımını göster. Her uçta TLS sürümünü, anahtar anlaşma grubunu ve şifre takımını doğrula. Yalnızca uyumsuz bağlantıları reddetmeyi başarı sayma. [process_test.go](process_test.go)
- [x] Go `crypto/tls` paketindeki `Config.CipherSuites` ayarının TLS 1.3 seçimini etkilemediğini hesaba kat. `VerifyConnection` ile uyumsuz seçimi reddetmenin istenen takımı seçtirmediğini test raporunda belirt. Gerekirse profili seçebilen, güvenlik incelemesinden geçmiş bir TLS uygulamasını değerlendir. Sonucu ve ek bağımlılıkları belgele. [REPORT.md](REPORT.md)
- [x] Her uç kendi TLS el sıkışmasını ve profil kontrollerini tamamladıktan sonra bağlantıyı uygulamaya versin. Özel kriptografik protokol tasarlama. [TestHandshake](tls_test.go)

## 2. Basit bir Go API’si oluştur

- [x] Go modülünü oluştur. [go.mod](go.mod)
- [ ] Seçilen TLS uygulamasıyla desteklenen en düşük Go sürümünü CI üzerinde doğrula.
- [x] Sunucuda `Listen`, `Accept`, `Addr` ve `Close`, istemcide `DialContext` sun. Ham bağlantılar `net.Conn` davranışını korusun. [TestListener](listener_test.go)
- [x] Sunucu sertifikasını ve özel anahtarını birlikte yükleyen bir yardımcı işlev sağla. İstemcide varsayılan olarak sistem güven deposunu kullan. Özel CA eklemeyi destekle ve hangi köklere güvenildiğini belgele. [TestHandshake](tls_test.go)
- [x] İstemci sunucu sertifikasının zincirini, geçerlilik süresini ve hedef adını doğrulasın. Doğrulamayı kapatan seçenek sunma. [TestHandshake](tls_test.go)
- [x] Özel anahtarları, oturum sırlarını ve mesaj içeriklerini günlüklere veya hata metinlerine yazma. Hata yollarında bağlantıları ve ayrılan kaynakları serbest bırak. [Hata testleri](tls_test.go) · [Kaynak temizliği](lifecycle_test.go)

## 3. İlk sürümün kabul ölçütleri

- [x] `examples/server` ve `examples/client` altında çalıştırılabilir örnekler hazırla. README’de kurulumdan ilk güvenli veri aktarımına kadar adımları göster. Geliştirici anahtar türetmesin veya nonce yönetmesin. [README.md](README.md)
- [x] `127.0.0.1:0` üzerinde çift yönlü aktarımı, eşzamanlı istemcileri, iptali, zaman aşımını ve temiz kapanışı test et. Her iki uçta anlaşılan algoritmaları denetle. [TCP test sonuçları](REPORT.md#yerel-tcp-doğrulaması)
- [x] Güvenilmeyen, süresi geçmiş veya yanlış hedef adına ait sertifikaları ve uyumsuz TLS profillerini reddet. Değiştirilmiş TLS kaydından uygulamaya veri ulaşmadığını doğrula. [tls_test.go](tls_test.go)
- [ ] `go test ./...`, `go test -race ./...` ve `go vet ./...` kontrollerini geçir. Üretim sürümünden önce bağımsız güvenlik incelemesi yaptır ve bulguları takip et.

## 4. Bağlantı ve kaynak yönetimi

- [x] Aktif bağlantı ve eşzamanlı el sıkışma sayılarına ayrı, yapılandırılabilir sınırlar koy. Bekleme kuyruğunu sınırla. Kapasite dolunca yeni bağlantılara nasıl davranılacağını belgele. [listener_test.go](listener_test.go)
- [x] El sıkışmalarını sınırlı sayıda eşzamanlı yürüt. Bir istemci el sıkışmasını yarıda bıraktığında boş kapasite varsa diğer istemci bağlanabilsin. Başarısız el sıkışması dinleyiciyi durdurmasın. [TestListener](listener_test.go)
- [x] Okuma, yazma ve el sıkışması için ayrı zaman aşımı desteği sağla. El sıkışmasına ait geçici süre sınırlarını bağlantıyı teslim etmeden kaldır. [listener_test.go](listener_test.go)
- [x] `net.Listener` uyumluluğunu derleme ve davranış testleriyle doğrula. `Close` bekleyen `Accept` çağrılarını uyandırsın ve teslim edilmemiş bağlantıları temizlesin. [TestListener](listener_test.go)
- [x] Kontrollü kapanış için `Shutdown(ctx)` davranışını tanımla. Yeni bağlantı alımını durdur, aktif işlemlere süre tanı ve süre dolduğunda kalan bağlantıları kapat. [TestListener, TestCleanClose](listener_test.go)
- [x] Tekrarlanan bağlantı, iptal ve kapanış testlerinde goroutine, zamanlayıcı ve dosya tanıtıcısı sayılarının sürekli artmadığını doğrula. [TestConnectionLifecycle](lifecycle_test.go) · [Ölçümler](REPORT.md)

## 5. İsteğe bağlı mesajlaşma katmanı

- [x] `Send` ve `Receive` işlevlerini ayrı bir mesaj bağlantısı türünde sun. Aynı bağlantıda ham akış ve mesaj okuma işlemlerinin birbirinin baytlarını tüketmesini önle. [message_test.go](message_test.go)
- [x] Uzunluk önekli çerçeve biçimini belgele. Başlık boyutunu, bayt sırasını, uzunluğun kapsadığı alanları ve boş mesaj davranışını belirt. [README.md](README.md)
- [x] Gelen ve giden mesaj boyutuna yapılandırılabilir bir üst sınır koy. Başlıkta bildirilen uzunluğu bellek ayırmadan önce denetle. Tamsayı dönüşümlerinin ve boyut hesaplarının taşmasını önle. [message_test.go](message_test.go)
- [x] Başlığı ve gövdeyi tam oku. Yarım kalan çerçeveyi uygulamaya teslim etme. Çerçeve sınırı kaybolduğunda bağlantıyı kapat. Kısa yazmaları ve eşzamanlı gönderimlerde mesaj bütünlüğünü test et. [message_test.go](message_test.go)
- [x] Parçalanmış mesajları, tek okumada gelen birden çok mesajı ve tam sınırdaki mesajları test et. Sınırı bir bayt aşan mesajı reddet. [message_test.go](message_test.go)

## 6. Kalite ve performans

- [x] El sıkışma süresi, bağlantı başına bellek, saniyedeki bağlantı sayısı ve veri aktarım hızı için benchmark hazırla. Standart `crypto/tls` ile karşılaştırırken her ölçümün gerçek TLS profilini ve donanımını kaydet. [benchmark_test.go](benchmark_test.go)
- [x] Mesaj ayrıştırıcısını ve varsa kontrol mesajı işleyicisini Go fuzz testlerine al. Bulunan hataları kalıcı regresyon testlerine dönüştür. [message_test.go](message_test.go)
- [ ] Linux, Windows ve macOS üzerinde CI testleri çalıştır. Desteklenen ortamlarda yarış denetimini etkinleştir.
- [x] `errors.Is` ile ayırt edilebilen hata türleri tanımla. İptal, zaman aşımı, profil uyuşmazlığı ve geçersiz mesaj hatalarını test et. [message_test.go](message_test.go)
- [x] Güvenlik modelini ve kapsam dışı tehditleri belgele. Sunucuyu doğrulamanın istemciyi tanımlamadığını ve hibrit anahtar anlaşmasının sertifika imza algoritmasını belirlemediğini açıkla. İsteğe bağlı mTLS desteğini değerlendir. [README.md](README.md)

## 7. Heartbleed ve benzeri bellek sızıntılarını önle

Heartbleed (CVE-2014-0160), eski OpenSSL sürümlerinin TLS Heartbeat işleme kodundaki eksik uzunluk denetiminden kaynaklandı. Uygulama düzeyinde canlılık kontrolü eklenirse aynı tür hataya karşı aşağıdaki kontrolleri uygula.

- [x] TLS Heartbeat uzantısına ihtiyaç olmadığını doğrula. Uzantıyı etkinleştirme ve özel bir TLS Heartbeat işleyicisi yazma. Seçilen TLS uygulamasının sürümünü ve etkin özelliklerini kaydet. [REPORT.md](REPORT.md)
- [x] Ham `net.Conn` akışına otomatik kontrol baytları ekleme. Canlılık kontrolü gerekiyorsa yalnızca iki ucun da desteklediği mesajlaşma modunda, varsayılan olarak kapalı bir `PING` / `PONG` seçeneği sun. [ping_test.go](ping_test.go)
- [x] Sabit boyutlu kontrol mesajları kullan. Geçerli bir `PING` için önceden tanımlanmış bir `PONG` üret. Karşı tarafın gönderdiği serbest içeriği, bildirdiği uzunluğu veya alım tamponunu yanıta kopyalama. [ping_test.go](ping_test.go)
- [x] Kontrol mesajının türünü ve beklenen uzunluğunu başlıkta doğrula. Eksik, fazla uzun veya tanımsız kontrol çerçevesine yanıt verme. Çerçeve bozuksa bağlantıyı kapat. `PONG` mesajına tekrar yanıt verme. [ping_test.go](ping_test.go)
- [x] Tampon havuzu kullanılıyorsa yalnızca gerçekten yazılmış baytları gönder. Yeni bir bağlantıya önceki bağlantının tampon içeriğini aktarma. Uygulamanın hâlâ kullandığı bir tamponu havuza iade etme. [ping_test.go](ping_test.go)
- [x] **Kabul testi** — İlk bağlantıda ayırt edilebilir bir test dizisi kullan, ardından aynı tamponu ikinci bağlantıda yeniden kullandır. Geçerli istekte yalnızca beklenen sabit yanıtın döndüğünü, bozuk istekte hiç kontrol yanıtı üretilmediğini ve eski dizinin hiçbir yanıta sızmadığını doğrula. [ping_test.go](ping_test.go)

## 8. Yavaş istemci ve aşırı trafik nedeniyle kaynak tükenmesini sınırla

- [x] El sıkışması ve mesaj çerçevesi için toplam süre sınırı uygula. Her yeni bayt geldiğinde süreyi baştan başlatma. Yarım bırakılan işlemin süre dolunca kapasiteyi serbest bıraktığını test et. [message_test.go](message_test.go)
- [x] Mesajlaşma modunda bağlantı başına ve sunucu genelinde bekleyen bayt miktarını sınırla. Okumayan istemciler için yazma süresi ve kuyruk sınırını uygula. Kuyruk dolduğunda sınırsız goroutine başlatma. [message_test.go](message_test.go)
- [x] Canlılık kontrolü açıksa gelen ve giden kontrol mesajlarının hızını sınırla. Aynı anda en fazla bir yanıt bekle. Beklenmeyen `PONG` bağlantı süresini uzatmasın. Yanıt süresi dolunca bağlantıyı kapat ve zamanlayıcıyı temizle. [ping_test.go](ping_test.go)
- [x] Tekrarlanan protokol hatalarının günlükleri doldurmasını önle. Hata sayılarını toplu ölç, günlük hızını sınırla ve kullanıcı denetimindeki verileri ölçüm etiketi olarak kullanma. [listener.go](listener.go)
- [x] **Kabul testi** — Yerel testte yavaş okuyan, mesajı yarım bırakan ve sık kontrol mesajı gönderen istemcileri birlikte çalıştır. Kuyruk ve bağlantı sayaçlarının ayarlanan sınırları aşmadığını, yük kalkınca yeni bir istemcinin bağlanabildiğini doğrula. [ping_test.go](ping_test.go)
- [x] Ağ kapasitesini tüketen yoğun trafik için işletim sistemi ve ağ düzeyindeki önlemleri dağıtım belgelerinde belirt. Kütüphanenin koruma kapsamını açıkça sınırla. [README.md](README.md)

## 9. Güvenlik regresyonlarını sürümden önce yakala

- [ ] CI üzerinde `govulncheck ./...` çalıştır. Go ve modül sürümlerini kaydet. Harici TLS uygulaması kullanılıyorsa derlenen veya çalışma anında yüklenen sürümü ayrıca denetle ve üreticinin güvenlik duyurularını izle.
- [x] Ayrıştırıcı testlerine boş girdi, yarım başlık, eksik gövde, sınır dışı uzunluk, bilinmeyen tür ve art arda gelen geçerli/geçersiz çerçeveleri ekle. Panik, sonsuz bekleme, sınır dışı bellek tahsisi ve kısmi mesaj teslimini hata say. [message_test.go](message_test.go)
- [x] Negatif testleri yerel, sınırları belirlenmiş bir test ortamında çalıştır. Her güvenlik düzeltmesi için hatanın geri gelmesini yakalayan bir test ekle. [message_test.go](message_test.go)
- [x] Sürüm raporunda kullanılan TLS uygulamasını, doğrulanan profili, uygulanan kaynak sınırlarını, test sonuçlarını ve çözülmemiş bulguları belirt. [REPORT.md](REPORT.md)

## 10. İşletim ve sürüm hazırlığı

- [x] TLS tamamlandıktan sonra teslim süresi dolan bağlantıları ayrı say. Kapasitenin geri geldiğini ve sonraki bağlantının kullanılabildiğini doğrula. [TestAcceptTimeoutReleasesCapacity](listener_test.go)
- [x] Aynı dinleyicide 1.000 bağlantı ve 1.000 iptal boyunca kaynakları ölç. [Genişletilmiş kaynak testi](REPORT.md#genişletilmiş-kaynak-testi)
- [x] Depo kılavuzunu Go araç zincirine ve gerçek dizin yapısına göre güncelle. [AGENTS.md](AGENTS.md)
- [x] [TCP benchmark’larını](TESTING.md#yerel-tcp-performansı) gerçek soketlerle üç kez çalıştır. Ortamı, bağlantı hızını, Go tahsislerini ve aktarım hızını raporla. [Sonuçlar](REPORT.md#tcp-performans-sonuçları)
- [x] Linux yük testinde süreç belleğini, açık tanıtıcıları, goroutine ve dinleyici sayaçlarını kaydet. Ortak test akışını işletim sistemi borularıyla doğrula. [Sonuçlar](REPORT.md#linux-yük-testi)
- [x] Uzun süreli gerçek TCP yükünde süreç belleğini, açık tanıtıcıları ve dinleyici sayaçlarını izle. Yük sona erdiğinde kaynakların durumunu kaydet. [12.001 oturumun sonuçları](REPORT.md#gerçek-tcp-yük-testi)
- [x] GitHub depo yolu kesinleşince modül adını, örnekleri ve `soak_linux_test.go` içindeki `internal/soakmem` içe aktarma yolunu birlikte güncelle. Üç örneği yeniden derle ve kılavuzu yeniden üret. [Sonuçlar](REPORT.md#sürüm-hazırlığı-kontrolleri)
- [x] Yayımlamadan önce izlenen ve sahnelenen dosyaları yerel anahtar, sertifika ve araçlar açısından kontrol et. [Devir notları](HANDOFF.md#github-ve-sürüm-hazırlığı) [Sonuçlar](REPORT.md#sürüm-hazırlığı-kontrolleri)

- [x] Aktarım tahsislerini Go bellek profiliyle incele. [Profil ve sonuçlar](REPORT.md#aktarım-tahsislerinin-incelenmesi)
- [x] [Tampon değişikliği sonrası gerçek TCP tahsislerini](HANDOFF.md#yeni-oturumda-buradan-başlayın) tekrar ölç ve ilk bağlantı turundaki değişkenliği ayrı süreçlerde kontrol et. [Sonuçlar](REPORT.md#tampon-değişikliği-sonrası-tcp)
- [x] GitHub Pages için Türkçe kullanım kılavuzu ve çalıştırılabilir mesaj örneği hazırla. [Kılavuz](docs/tr.html) · [Güncellik testi](internal/guide/main_test.go)

- [x] Aynı süreçte yük ve dinlenme turlarını destekle. Go ve glibc bellek ölçümlerini ayrı raporla. [603 oturumluk boru testi](REPORT.md#tekrarlı-yük-ve-dinlenme)
- [x] [Üç turlu gerçek TCP testi](TESTING.md#aynı-süreçte-yük-ve-dinlenme) ile dinlenme örneklerini karşılaştır. Sonuçları ve ölçüm sınırlarını kaydet. [10.803 oturumun sonuçları](REPORT.md#üç-turlu-gerçek-tcp-testi)

- [x] glibc önbelleği ve Go paralelliğinin ölçümlere etkisini sabit oturum sayısıyla karşılaştır. [32.400 oturumun sonuçları](REPORT.md#glibc-bellek-karşılaştırması)
- [x] [LeakSanitizer denemesini](HANDOFF.md#bellek-incelemesi) desteklenen Linux ortamında tamamla ve tarama sonucunu kaydet. [Sonuçlar](REPORT.md#sürüm-hazırlığı-kontrolleri)

## 11. Eğitim örnekleri ve iki dilde yayın

- [x] İngilizce ve Türkçe API ve kullanım kılavuzlarını aynı kaynaklardan üret. [English](docs/index.html) · [Türkçe](docs/tr.html) · [Test](internal/guide/main_test.go)
- [x] İki eşin doğrudan konuştuğu TCP örneğini hazırla ve doğrula. [Chat](examples/chat/main.go) · [Sonuçlar](REPORT.md#eğitim-örnekleri)
- [x] İki sayı ve işlemi istemciden alıp sunucuda hesapla. [Calculator](examples/calculator/main.go) · [Sonuçlar](REPORT.md#eğitim-örnekleri)

## Teknik kaynaklar

- [OpenSSL güvenlik duyuruları ve CVE-2014-0160](https://openssl-library.org/news/vulnerabilities/index.html#CVE-2014-0160)
- [RFC 6520, bölüm 4 — TLS Heartbeat mesajının uzunluk denetimi](https://www.rfc-editor.org/rfc/rfc6520.html#section-4)
- [Go crypto/tls — yapılandırma ve el sıkışması](https://pkg.go.dev/crypto/tls#Config)
- [Go güvenlik açığı denetimi](https://go.dev/doc/security/vuln/)
