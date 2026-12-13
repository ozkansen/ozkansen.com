# IndexItem



## Purpose
Seçili iş veya yazıyı numara, başlık, tek satır özet ve tarihle kompakt bir dizin satırında sunar.

## Variants
- work
- post

## Sizes
- None specified.

## Tokens
- `color.text.primary`
- `color.text.secondary`
- `color.border.base`
- `color.accent.primary`
- `typography.display.family`
- `typography.label.size`
- `spacing.md`
- `motion.fast`

## States
- default
- hover
- focus-visible
- visited

## Behavior
Hover/odakta numara yeşile döner, başlık 2px sağa kayar, ok 3px sağa gider; yalnız renk ve transform, 140ms.

## Accessibility
Tüm satır tek bağlantıdır; görünür başlık erişilebilir adı taşır, ok aria-hidden. Odak halkası satırın tamamını sarar.

## Responsive
Mobilde numara üstte kalır, özet gizlenmez; başlık iki satıra kırılabilir.

## Use when
Ana sayfa dizininde ve liste sayfalarında.

## Avoid when
Uzun özetli kart düzenlerinde; orada PostCard kullanılmalı.

## Related components
- SectionLabel
