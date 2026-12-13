# Index List



## Purpose
İş ve yazıları kart yerine ince çizgilerle ayrılmış, taranabilir bir editoryal dizin olarak listeler.

## Composition
- SectionLabel
- IndexItem

## Behavior
Satırların tamamı tıklanabilir; hover'da hafif sağa kayma. Tarih ve kategori ikincil tonda kalır.

## Responsive
Mobilde tek kolon; iş özeti iki satıra kırılır, tarih başlığın altına iner.

## Accessibility
Bağlantı metni başlıktır; numara ve ok dekoratiftir. Satır arası boşluk en az 12px, dokunma hedefi 44px'e yakın.

## Guidance
Bir listede 2-3 öğe tut; daha fazlası ana sayfanın kompaktlığını bozar. Sayaç (02) ve 'tümü' bağlantısı isteğe bağlı.

## Tokens
- `color.border.base`
- `spacing.md`
- `typography.label.size`
- `motion.fast`
