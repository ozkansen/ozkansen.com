# SectionLabel



## Purpose
Bölümleri numara, büyük harf etiket ve ince kuralla ayırır; kart kullanmadan hiyerarşi kurar.

## Variants
- with-count
- with-action

## Sizes
- None specified.

## Tokens
- `typography.label.size`
- `typography.label.tracking`
- `color.text.secondary`
- `color.border.base`

## States
- default

## Behavior
Statik; sayı ve etiket aynı satırda, sağda sayaç veya 'tümü' bağlantısı.

## Accessibility
Etiket metni 11px ve 0.14em aralıklı; büyük harf dönüşümü CSS ile, okunan metin bozulmaz.

## Responsive
Dar ekranda sayaç/aksiyon alt satıra düşmez; etiket kısalır.

## Use when
İşler, yazılar, deneyim gibi listelerin başında.

## Avoid when
Tek öğeli, kendi başlığı olan bloklarda.

## Related components
- IndexItem
