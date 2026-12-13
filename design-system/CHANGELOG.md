# Changelog

## 0.3.0 — 2026-12-13 (MINOR)

- Onaylanan kapak + devam sayfası yapısını, yüksek çözünürlük davranışını ve yeni bileşenleri tasarım sistemine kaydet.
- Decision: Ana sayfa kapak + devam sayfası olarak ikiye ayrıldı: kapak 860px'te sabit, altında tüm işler, yazılar, deneyim ve iletişim. 1600px+ için genişlik 1320px ve hero 104px.
- Updated tokens: none.
- Added components: WorkLedgerRow, ExperienceStrip, ContactBlock.
- Added patterns: Continuation Sheet.
- Affected components: none detected.
- Affected patterns: none detected.

## 0.2.0 — 2026-12-13 (MINOR)

- Yüksek çözünürlüklü ve uzun ekranlar için kapak yüksekliğini sınırla; 1600px+ genişlikte içerik ve hero ölçeğini büyüt; kapak altında ikinci dosya bölümüne yer aç.
- Decision: Yüksek çözünürlükte kapak 860px'te sabitlenir; 1600px+ için genişlik 1320px ve hero 104px'e kadar büyür. Kapak altında tüm işler, yazılar, deneyim ve iletişimden oluşan ikinci dosya bölümü akar.
- Updated tokens: `layout.maxWide`, `layout.coverMax`, `typography.hero.sizeWide`, `breakpoints.xl`.
- Added components: none.
- Added patterns: none.
- Affected components: none detected.
- Affected patterns: none detected.

## 0.1.0 — 2026-12-13

- Initial draft Design System specification.
