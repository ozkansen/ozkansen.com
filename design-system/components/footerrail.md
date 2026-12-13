# FooterRail

## Purpose
Telif ve "Başa dön" bağlantısını taşıyan ince kapanış şeridi. E-posta ve sosyal bağlantılar artık ContactBlock içinde yaşar; footer bunları tekrarlamaz.

## Variants
- desktop
- compact

## Sizes
- None specified.

## Tokens
- `color.text.secondary`
- `color.accent.primary`
- `color.border.base`
- `typography.label.size`

## States
- default
- hover
- focus-visible

## Behavior
"Başa dön" hover'da alt çizgi kazanır; sayfa başına yumuşak kaydırma yalnız reduced-motion kapalıyken çalışır.

## Accessibility
"Başa dön" bağlantısı 24x24px dokunma alanına genişletilir; görünür metin erişilebilir adı taşır. Telif düz metindir.

## Responsive
Mobilde tek satır kalır; telif ve bağlantı arasında en az 16px boşluk korunur.

## Use when
Her public sayfanın en altında, ContactBlock'tan sonra.

## Avoid when
Footer'da e-posta veya sosyal bağlantıları tekrarlamak için.

## Related components
- ContactBlock
- Masthead
