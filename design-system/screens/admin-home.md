# admin-home

# Yönetim — Ana Sayfa Editörü

**Durum:** Uygulandı — templ + Tailwind + htmx + Alpine
**Kapsam:** `/admin`, `/admin/giris`, `/admin/ana-sayfa`

## 1. Amaç

Tek yazarın ana sayfa metinlerini, iş sırasını ve yazı yayın durumunu tarayıcıdan yönetmesi. Public sayfanın editoryal kimliği korunur; admin daha yoğun ve işlevseldir.

## 2. Kabuk

- Üst bar: wordmark, "Yönetim" etiketi, kullanıcı e-postası, CSRF'li çıkış.
- Sol sidebar (masaüstü 180px): Genel Bakış, Ana Sayfa, Siteyi gör.
- Mobilde sidebar yatay gezinmeye dönüşür; tablolar yatay kaydırılır.
- Kart/gölge yok; 1px kurallar, kağıt zemin, yeşil tek vurgu. Aynı tokenlar, daha sıkı boşluk.

## 3. Giriş

- `/admin/giris`: 420px dar form; e-posta + şifre + CSRF.
- Hatalar tek cümle, alanları koruyarak; 5 deneme / 15 dk IP+e-posta sınırı.
- Başarılı girişte scs oturumu yenilenir; `user_id` + `session_epoch` yazılır.
- Çerez: geliştirmede `session`, üretimde `__Host-session`; HttpOnly, SameSite=Lax, Secure.

## 4. Genel Bakış

- Projeler, yazılar ve öne çıkan iş sayacı; serif büyük sayılar.
- "Ana sayfayı düzenle" ve "Siteyi gör" kısayolları.
- Sayaçlar 0 ise boş durum metni; seed/oluşturma yönlendirmesi.

## 5. Ana Sayfa editörü

Bölümler:
1. **Kimlik:** ad, SEO başlığı/açıklaması.
2. **Kapak:** üst etiketler, 3 hero satırı (metin + italik vurgu), standfirst, hakkımda notu/bağlantı etiketi.
3. **Şu an:** etiket, ana satır, meta.
4. **Devam sayfası:** folio etiketleri, deneyim notu/sayacı, 4 deneyim satırı.
5. **İletişim:** davet cümlesi, e-posta, 3 sosyal bağlantı (etiket/URL/dış bağlantı).
6. **Projeler:** satır başına öne çıkar, sıra, yayında; htmx ile yerinde kaydet.
7. **Yazılar:** yayında/taslak rozeti; htmx ile tek tuşla durum değiştir.

Form davranışı:
- Ana form htmx ile `POST /admin/ana-sayfa`; `#save-status` fragmentı "Kaydedildi"/hata gösterir.
- Sticky alt bar: kaydedilmemiş değişiklik uyarısı + Kaydet.
- Alpine: `dirty` durumu, `beforeunload` uyarısı, `htmx:after:request` ile temizlenir.
- Proje/yazı formları kendi htmx hedeflerini `outerHTML` ile değiştirir; sayfa yenilenmez.
- Normal POST (JS kapalı) çalışır; başarıda `?kaydedildi=1` ile döner.

## 6. Doğrulama ve güvenlik

- Tüm admin POST'larında CSRF hidden alanı; sabit zamanlı karşılaştırma.
- `Cache-Control: no-store`, `X-Robots-Tag: noindex, nofollow`.
- `RequireAdmin`: oturum + kullanıcı + `session_epoch` doğrulanır.
- E-posta `mail.ParseAddress`; sosyal URL şemaları http/https/mailto/relative ile sınırlı.
- Hero en az bir satır; ad ve SEO başlığı zorunlu.
- Parola argon2id; ilk kullanıcı `ADMIN_EMAIL`/`ADMIN_PASSWORD` ile boot'ta.

## 7. Duyarlı ve erişilebilirlik

- 900px altında sidebar yatay; tablolar `overflow-x-auto`.
- Görünür odak, 2px yeşil halka; inputlarda `focus:border-accent`.
- Her alan `label` içinde; hata `role="alert"`; kaydetme `aria-live="polite"`.
- htmx varken de form normal POST ile çalışır.
- Admin sayfaları arama motorlarına kapalı.

## 8. Kabul ölçütleri

- Giriş yapmadan `/admin` → `/admin/giris` (303).
- Giriş sonrası dashboard 200; sayaçlar DB ile aynı.
- Ana sayfa kaydı public sayfaya anında yansır.
- Proje sırası/öne çıkarma/yayın ve yazı durumu htmx ile yerinde değişir.
- CSRF'siz POST 403; 6. hatalı giriş 429.
- Lighthouse (admin): A11y 100, Best Practices 100, SEO 100.
- `go test ./...` ve `go vet ./...` temiz.
