# ExperienceStrip



## Purpose
Sektör, rol, süre ve stack'i şirket adı vermeden dört etiket/değer satırında özetler.

## Variants
- default

## Sizes
- None specified.

## Tokens
- `color.text.secondary`
- `color.border.base`
- `typography.display.family`
- `typography.label.size`
- `typography.label.tracking`
- `spacing.md`

## States
- default

## Behavior
Statik; hover veya animasyon yok. Değerler serif, etiketler küçük büyük harf sans.

## Accessibility
dl/dt/dd olarak işaretlenir; değerler etiketle birlikte okunur. Renk tek başına anlam taşımaz.

## Responsive
900px altında üst kural ve tek kolon; etiket 4rem, değer serif 1.3rem.

## Use when
Devam sayfasında ve hakkımda sayfasında deneyim özeti olarak.

## Avoid when
Şirket adlı veya tarih aralıklı tam CV zaman çizelgesi gerektiğinde.

## Related components
- SectionLabel
- ContactBlock
