# Editoryal Dosya

## Fikir

ozkansen.com bir portfolyo vitrini değil, basılı bir **kişisel dosya** gibi davranır. Ziyaretçi ilk ekranda kim olduğunu, ne yaptığını ve şu an nerede durduğunu görür; gerisi numaralı bir içindekiler sayfası gibi açılır. Sakinlik bir geri çekilme değil, ustalık göstergesidir: az sayıda ve doğru karar.

**İmza:** Solda büyük serif konum cümlesi, altında koyu yeşil "ŞU AN" şeridi; sağda ince kurallarla ayrılmış numaralı iş/yazı dizini. Kart yok, gölge yok, yuvarlak köşe yok.

## Izgara ve yoğunluk

- 12 kolon; masaüstünde 7 kolon anlatı + 1 boşluk + 4 kolon dizin.
- Maksimum genişlik 1160px; gutter `clamp(1.25rem, 3vw, 2.75rem)`.
- 4px tabanlı boşluk ölçeği; bölüm aralığı mobilde 40px, masaüstünde 64px civarı.
- "Kompakt" = tek ekran, kısa metin, sıkı hizalama. Küçük gövde yazısı veya sıkışmış satır aralığı değil.
- 900px altında tek kolon; hero ilk ekranda, dizin hemen altında.

## Tipografi

- **Display:** Newsreader (variable serif, latin-ext). Hero `clamp(3.25rem, 7.6vw, 5.75rem)`, satır aralığı 0.92, harf aralığı -0.035em.
- **Gövde:** Inter. 17px, 1.6 satır aralığı; standfirst 17-19px.
- **Etiket/meta:** Inter 11px, büyük harf, 0.14em aralık. Yalnızca gerçek bölüm etiketlerinde; süs eyebrow olarak değil.
- Tek tipografik vurgu: hero'da bir kelimenin italik olması. Renkli kelime vurgusu kullanılmaz.
- Okuma ölçüsü 58ch; standfirst 34rem'i geçmez.

## Renk

| Rol | Değer | Kullanım |
|---|---|---|
| canvas | #FAF9F6 | sayfa zemini |
| surface.base | #FFFFFF | nadir yükseltilmiş yüzey |
| surface.subtle | #F3F0E8 | seçim/ikincil blok |
| text.primary | #1A1A18 | ana metin |
| text.secondary | #6B6B66 | meta, özet |
| accent.primary | #1F5136 | bağlantı, şerit, odak |
| accent.hover | #17402A | hover |
| accent.subtle | #E8EFE9 | seçim zemini |
| accent.contrast | #FAF9F6 | yeşil üzerinde metin |
| border.base | #E3E0D8 | ince kurallar |
| focus | #1F5136 | odak halkası |

Kontrast: ana metin 16:1, ikincil metin 5.6:1, yeşil/kağıt 8:1, krem/yeşil 8.3:1. Tümü WCAG 2.2 AA normal metin eşiğinin üstünde. Renk tek başına durum taşımaz.

## Yüzey ve çizgi

- Yalnızca 1px kural çizgileri ve düz renk blokları. Gölge, gradyan, cam efekti, neon yok.
- Köşe yarıçapı yüzeylerde 0; form kontrollerinde 2px; etiketlerde 999px (nadir).
- Yeşil şerit tek dolgu alanıdır; sayfada bir kez kullanılır.

## Hareket

- 140-220ms, `cubic-bezier(0.2, 0.65, 0.25, 1)`.
- Yalnızca opacity, renk ve transform. Scroll animasyonu, parallax, carousel yok.
- `prefers-reduced-motion: reduce` tüm geçişleri kapatır.

## İçerik sesi

- Türkçe, birinci tekil şahıs, kısa cümle. "Merhaba, ben..." ve emoji yok.
- CV yok; işveren, müşteri, ekip veya proje kod adı yok. Kanıt: sektör + rol + yıl, vaka çalışması ve yazı.
- Ölçülebilir iddia varsa sayı; yoksa sayı uydurma. "Yüksek hacim" gibi ifadeler tek başına yeterli değilse somutlaştır.

## Erişilebilirlik

- Semantik header/nav/main/footer, tek h1, sıralı başlıklar, `lang="tr"`.
- Atlama bağlantısı, görünür 2px odak halkası, 24x24px minimum hedef (mümkünse 44px).
- Mobil menü gerekmiyorsa JS ekleme; üç bağlantı satır içinde kalsın.
- Form ve admin ekranları aynı tokenları daha yoğun kullanır.

## Kaçınılacaklar

- Generic dev-portfolyo: koyu slate + indigo parlaklık, "Hello, I'm", terminal taklidi, kart galerisi.
- Her bölümde tekrarlanan büyük harf etiket, her başlıkta renkli kelime, gereksiz numaralandırma.
- İçerik zayıfken boşlukla doldurulmuş süslü sayfalar.

## Iteration — 2026-12-13

# Editoryal Dosya

## Fikir

ozkansen.com bir portfolyo vitrini değil, basılı bir **kişisel dosya** gibi davranır. İlk ekran bir kapaktır: ziyaretçi kim olduğunu, ne yaptığını ve şu an nerede durduğunu görür. Kapağın hemen altında aynı dosyanın devam sayfası açılır: tüm işler, yazılar, deneyim ve iletişim. Sakinlik bir geri çekilme değil, ustalık göstergesidir: az sayıda ve doğru karar.

**İmza:** Solda büyük serif konum cümlesi, altında koyu yeşil "ŞU AN" şeridi; sağda ince kurallarla ayrılmış numaralı iş/yazı dizini. Devam sayfasında tam genişlikte numaralı iş ledger'ı, yazı listesi, deneyim şeridi ve büyük serif e-posta. Kart yok, gölge yok, yuvarlak köşe yok.

## Kapak ve devam

- **Kapak:** 1440x900'de tam ekran. Yüksekliği `min(100svh - header, 860px)`; uzun ekranlarda sonsuz gerilmez.
- **Devam:** Kapak bittikten hemen sonra başlar. 1200px+ yükseklikte "DOSYA 02 · DEVAM" etiketi ilk ekranın altında görünür ve kaydırmayı davet eder.
- 1440x900'de devam sayfası katlanın altındadır; 1600px+ genişlikte içerik 1320px, hero 104px olur.
- Kapak sağdaki dizin bir teaser'dır: 2 iş + 2 yazı. Tamamı devam sayfasındadır; tekrar eden başlıklar editoryal olarak beklenir.

## Izgara ve yoğunluk

- 12 kolon; masaüstünde 8 kolon anlatı + 4 kolon dizin.
- Maksimum genişlik 1160px; 1600px+ için 1320px. Gutter `clamp(1.25rem, 3vw, 2.75rem)`.
- 4px tabanlı boşluk ölçeği; bölüm aralığı mobilde 40px, masaüstünde 64px civarı.
- "Kompakt" = kapakta tek ekran, kısa metin, sıkı hizalama. Küçük gövde yazısı veya sıkışmış satır aralığı değil.
- 900px altında tek kolon; kapak doğal yüksekliğinde akar, devam sayfası altında.

## Tipografi

- **Display:** Newsreader (variable serif, latin-ext). Hero `clamp(3.25rem, 7.6vw, 5.75rem)`; 1600px+ için `clamp(5.5rem, 6.2vw, 6.5rem)`. Satır aralığı 0.92, harf aralığı -0.035em.
- **Gövde:** Inter. 17px, 1.6 satır aralığı; standfirst 17-19px.
- **Etiket/meta:** Inter 11px, büyük harf, 0.14em aralık. Yalnızca gerçek bölüm etiketlerinde; süs eyebrow olarak değil.
- Tek tipografik vurgu: hero'da bir kelimenin italik olması. Renkli kelime vurgusu kullanılmaz.
- Okuma ölçüsü 58ch; standfirst 34rem'i geçmez. Devam ledger başlıkları 2.15rem'e kadar.

## Renk

| Rol | Değer | Kullanım |
|---|---|---|
| canvas | #FAF9F6 | sayfa zemini |
| surface.base | #FFFFFF | nadir yükseltilmiş yüzey |
| surface.subtle | #F3F0E8 | önizleme/ikincil blok |
| text.primary | #1A1A18 | ana metin |
| text.secondary | #6B6B66 | meta, özet |
| accent.primary | #1F5136 | bağlantı, şerit, e-posta, odak |
| accent.hover | #17402A | hover |
| accent.subtle | #E8EFE9 | seçim zemini |
| accent.contrast | #FAF9F6 | yeşil üzerinde metin |
| border.base | #E3E0D8 | ince kurallar |
| focus | #1F5136 | odak halkası |

Kontrast: ana metin 16:1, ikincil metin 5.6:1, yeşil/kağıt 8:1, krem/yeşil 8.3:1. Tümü WCAG 2.2 AA normal metin eşiğinin üstünde. Renk tek başına durum taşımaz.

## Yüzey ve çizgi

- Yalnızca 1px kural çizgileri ve düz renk blokları. Gölge, gradyan, cam efekti, neon yok.
- Köşe yarıçapı yüzeylerde 0; form kontrollerinde 2px; etiketlerde 999px (nadir).
- Yeşil şerit kapakta tek dolgu alanıdır; devam sayfasında büyük e-posta yeşil metindir, ikinci bir dolgu bloğu açılmaz.

## Hareket

- 140-220ms, `cubic-bezier(0.2, 0.65, 0.25, 1)`.
- Yalnızca opacity, renk ve transform. Scroll animasyonu, parallax, carousel yok.
- `prefers-reduced-motion: reduce` tüm geçişleri ve yumuşak kaydırmayı kapatır.

## İçerik sesi

- Türkçe, birinci tekil şahıs, kısa cümle. "Merhaba, ben..." ve emoji yok.
- CV yok; işveren, müşteri, ekip veya proje kod adı yok. Kanıt: sektör + rol + yıl, vaka çalışması ve yazı.
- Ölçülebilir iddia varsa sayı; yoksa sayı uydurma. "Yüksek hacim" tek başına yetmiyorsa somutlaştır.
- Devam sayfasında iş ler numaralı ve tam genişlikte; yazılar tarihle; deneyim şirket adı vermeden alan/rol/süre/stack olarak.

## Erişilebilirlik

- Semantik header/nav/main/footer, tek h1, sıralı başlıklar, `lang="tr"`.
- Atlama bağlantısı, görünür 2px odak halkası, 24x24px minimum hedef (mümkünse 44px).
- Mobil menü gerekmiyorsa JS ekleme; üç bağlantı satır içinde kalsın.
- Devam ledger'ında numara ve ok `aria-hidden`; başlık erişilebilir adı taşır. Deneyim `dl/dt/dd` olarak işaretlenir.
- Form ve admin ekranları aynı tokenları daha yoğun kullanır.

## Kaçınılacaklar

- Generic dev-portfolyo: koyu slate + indigo parlaklık, "Hello, I'm", terminal taklidi, kart galerisi.
- Her bölümde tekrarlanan büyük harf etiket, her başlıkta renkli kelime, gereksiz numaralandırma.
- Kapağı uzun ekranda sonsuz gererek boşluk üretmek; yerine devam sayfasını göstermek.
- İçerik zayıfken boşlukla doldurulmuş süslü sayfalar.
