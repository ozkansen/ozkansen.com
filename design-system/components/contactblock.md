# ContactBlock



## Purpose
Sayfayı büyük serif e-posta bağlantısı, tek cümlelik davet ve sosyal bağlantılarla kapatır.

## Variants
- default

## Sizes
- None specified.

## Tokens
- `color.accent.primary`
- `color.text.primary`
- `color.text.secondary`
- `typography.display.family`
- `typography.label.size`
- `spacing.xl`
- `motion.fast`

## States
- default
- hover
- focus-visible

## Behavior
E-posta hover/odakta alt çizgi kazanır, ok 3px kayar; 140ms. Sosyal bağlantılar aynı satırda sağa yaslanır.

## Accessibility
E-posta mailto olarak açık ad taşır; odak halkası görünür. Bağlantı hedefleri 24x24px üstüne genişletilir.

## Responsive
Masaüstünde iki kolon (mesaj/e-posta + sosyal); 900px altında tek kolon ve soldan hizalı bağlantılar.

## Use when
Ana sayfa devamının ve hakkımda sayfasının sonunda.

## Avoid when
Footer'da aynı bağlantıları tekrarlamak için; FooterRail sadece telif ve başa dön taşır.

## Related components
- FooterRail
- ExperienceStrip
