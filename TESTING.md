# TCP ve bellek testleri

Komutları depo kökünden çalıştırın. [Kurulum](README.md#yerel-deneme) bölümündeki araçlar gerekir. Testler kendi geçici sertifikalarını üretir. Önceki ölçümler ve ortam bilgileri [test raporunda](REPORT.md) yer alır.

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
