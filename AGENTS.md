# Repository Guidelines

Start with [HANDOFF.md](HANDOFF.md) for the latest verified results, open checks and next task. Update the handoff after significant changes.

## Project Structure

The Go package and its tests live at the repository root. Runnable programs live under `examples/{client,server,messages,chat,calculator}`. The chat and calculator share `examples/internal/demo`. Regenerate both `docs/index.html` and `docs/tr.html` with `go run -buildvcs=false ./internal/guide` after editing the examples or guide template. After editing `internal/guide/guide.ts`, use TypeScript 5.9.3 and run `tsc -p internal/guide` to regenerate `docs/guide.js`. Generate temporary test identities with `identity`. Keep credentials out of the repository.

## Build, Test, and Development Commands

Use Go 1.27, cgo, a C compiler, pkg-config and OpenSSL development files supporting SecP384r1MLKEM1024. The local Linux checks used Go 1.27.5 and OpenSSL 4.1.1. The module has no third-party Go dependencies. Run from the repository root with cgo enabled.

```sh
go mod download
go build -buildvcs=false ./...
go vet -buildvcs=false ./...
go test -buildvcs=false -count=1 ./...
go test -buildvcs=false -race -count=1 -timeout 120s ./...
gofmt -l *.go examples internal
```

Follow [README.md](README.md#quick-start) to generate a temporary certificate and run the examples. Set `EAYSTCP_REQUIRE_TCP=1` to require loopback tests. See [REPORT.md](REPORT.md#genişletilmiş-kaynak-testi) for the optional extended test.

## Coding Style and Naming

Follow the language’s standard formatting and naming conventions. Include formatter and linter configuration with the first code contribution if the tools require it. Use consistent indentation within each file. Choose descriptive module names that reflect a single responsibility.

## Testing Guidelines

Use the standard Go testing package. Add tests for new behavior and include a regression test when fixing a bug. Name tests after the condition and expected outcome, such as `TestRejectsEmptyInput`. For network tests, use the loopback interface and an operating-system-assigned port to avoid conflicts between concurrent runs.

## Commits and Pull Requests

Use short, imperative subjects such as `Add connection timeout tests`. Keep each commit focused on one change.

In each pull request, explain the change, link any relevant issue, and list the verification commands and results. If a check could not run, explain what prevented it.

## Türkçe geliştirme rehberi

Önce [devir notlarını](HANDOFF.md) oku. Go paketi ve testleri depo kökünde, beş çalıştırılabilir program `examples` altında bulunur. Sohbet ve hesap makinesi sertifika yüklemek için `examples/internal/demo` paketini kullanır. [Yerel deneme](README.md#yerel-deneme) adımlarıyla başla. Kimlik dosyalarını depoya koyma.

Go 1.27, cgo, C derleyicisi, pkg-config ve gerekli hibrit grubu destekleyen OpenSSL ile yukarıdaki komutları çalıştır. Yeni davranışları Go testleriyle, hata düzeltmelerini regresyon testleriyle doğrula. Ağ testleri için `127.0.0.1:0` ve geçici test kimliği için `identity` kullan. `EAYSTCP_REQUIRE_TCP=1` gerçek soket testlerini zorunlu tutar.

TypeScript arayüzü değişirse `tsc -p internal/guide` ile `docs/guide.js` dosyasını üret. Örnekler veya kılavuz değişirse `go run -buildvcs=false ./internal/guide` ile iki HTML dosyasını üret. `go test -buildvcs=false ./internal/guide` ile güncelliği denetle. Önemli değişiklikleri devir notlarına ve test raporuna kaydet. Her commit tek değişikliğe odaklansın. Çekme isteğinde ilgili sorunu, test sonuçlarını ve yapılamayan kontrollerin nedenlerini belirt.
