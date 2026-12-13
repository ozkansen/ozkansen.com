# WorkLedgerRow



## Purpose
Devam sayfasında tüm işleri tam genişlikte; büyük serif başlık, numara, tek satır özet ve sağda yıl/sektör/stack ile listeler.

## Variants
- default

## Sizes
- None specified.

## Tokens
- `color.text.primary`
- `color.text.secondary`
- `color.border.base`
- `color.accent.primary`
- `typography.display.family`
- `typography.label.size`
- `spacing.xl`
- `motion.fast`

## States
- default
- hover
- focus-visible
- visited

## Behavior
Satırın tamamı bağlantıdır. Hover/odakta numara ve ok yeşile döner, başlık 4px sağa kayar, ok 3px sağa ve yukarı gider; 140ms, yalnız renk/transform.

## Accessibility
Başlık erişilebilir adı taşır; numara ve ok aria-hidden. Odak halkası tüm satırı sarar; meta aynı bağlantının içinde, başlıktan sonra okunur.

## Responsive
Masaüstünde 4 kolon (numara, gövde, meta, ok); 900px altında 3 kolon ve meta gövdenin altına iner; 640px altında başlık 1.4rem, numara 1.25rem.

## Use when
Devam sayfasındaki tüm işler dizininde ve /projeler listesinde.

## Avoid when
Kapaktaki 2 öğelik teaser'da; orada IndexItem kullanılır.

## Related components
- IndexItem
- SectionLabel
