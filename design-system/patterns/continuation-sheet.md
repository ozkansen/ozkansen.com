# Continuation Sheet



## Purpose
Kapağın altında tüm işleri, yazıları, deneyimi ve iletişimi tek bir editoryal devam sayfası olarak açar; yüksek ekranlarda boşluk yerine içerik gösterir.

## Composition
- SectionLabel
- WorkLedgerRow
- IndexItem
- ExperienceStrip
- ContactBlock
- FooterRail

## Behavior
Kapak 860px'te sabitlenir; devam sayfası hemen altında başlar. 1440x900'de kapak tam ekran; 1200px+ yükseklikte DOSYA 02 etiketi görünür. Satırlar hover/odak dışında hareket etmez.

## Responsive
Masaüstünde 7/5 yazı-deneyim ızgarası; 900px altında tek kolon. Ledger 4 kolondan 3'e, sonra 2'ye iner.

## Accessibility
Tek h1 kapakta; devam sayfasında h2'ler sıralı. Numaralar ve oklar dekoratif; deneyim dl olarak işaretlenir. Tüm bağlantılar klavye ile erişilebilir.

## Guidance
Kart, gölge ve yuvarlak köşe yok. Kapaktaki 2+2 teaser tekrar eder; bu editoryal olarak beklenir. Devam sayfası tüm işleri (3-6) ve yazıları (4-8) taşır; daha fazlası liste sayfalarına aittir.

## Tokens
- `layout.coverMax`
- `layout.maxWide`
- `breakpoints.xl`
- `spacing.section`
- `color.border.base`
