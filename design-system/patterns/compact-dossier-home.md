# Compact Dossier Home

## Purpose
Ana sayfanın ilk ekranını, masaüstünde yaklaşık tek ekrana sığan editoryal bir "dosya kapağı" olarak kurar: solda büyük konum cümlesi ve yeşil şu an şeridi, sağda numaralı iş/yazı dizini. Kapak 860px'te sabitlenir; hemen altında Continuation Sheet başlar.

## Composition
- Masthead
- HeroStatement
- StatusBand
- SectionLabel
- IndexItem
- Continuation Sheet

## Behavior
Bölümler arası gezinme sayfa içi çapalarla; hover ve odak dışında hareket yok. Kapak yüksekliği `min(100svh - header, 860px)`; böylece 1440x900'de tam ekran, 1200px+ yükseklikte devam sayfasının "DOSYA 02" etiketi görünür.

## Responsive
1100px altında 7/4 oranı korunur; 900px altında tek kolona iner: hero, şu an, işler, yazılar. Mobilde kapak doğal yüksekliğinde akar; devam sayfası hemen altında başlar. 1600px+ genişlikte içerik 1320px'e, hero 104px'e kadar büyür.

## Accessibility
Tek h1, sıralı h2'ler, atlama bağlantısı, görünür odak, 44ch civarı okuma ölçüsü; yeşil şerit metni 8:1.

## Guidance
Kart, gölge, yuvarlak köşe ve gradyan yok. Yoğunluk küçük yazıdan değil, sıkı ızgara ve kısa metinden gelir. Kapaktaki sağ dizin 2 iş + 2 yazıyla sınırlıdır; tamamı Continuation Sheet'te açılır.

## Tokens
- `layout.max`
- `layout.maxWide`
- `layout.coverMax`
- `breakpoints.xl`
- `spacing.gutter`
- `spacing.section`
- `color.canvas`
- `color.border.base`
