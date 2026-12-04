import { Store } from "lucide-react";
import Image from "next/image";

// Shared shell for /login, /register, /verify-email, /forgot-password, /reset-password.
// Left: the page's form. Right: green brand panel (hidden on phones).
export default function AuthLayout({ children }: LayoutProps<"/">) {
  return (
    <div className="grid min-h-svh flex-1 bg-background p-3 lg:grid-cols-2 lg:gap-3">
      <main className="flex flex-col rounded-2xl bg-card px-6 py-8 sm:px-10">
        <div className="flex items-center gap-2.5">
          <span className="grid size-9 place-items-center rounded-lg bg-primary text-primary-foreground">
            <Store className="size-5" aria-hidden />
          </span>
          <span className="text-lg font-semibold tracking-tight">Grosirku</span>
        </div>

        <div className="mx-auto flex w-full max-w-sm flex-1 flex-col justify-center py-10">
          {children}
        </div>

        <p className="text-xs text-muted-foreground">© Grosirku</p>
      </main>

      <aside
        aria-hidden
        className="relative isolate hidden overflow-hidden rounded-2xl p-10 text-primary-foreground lg:flex lg:flex-col"
        // Deep green behind the text (top-left, keeps white text >= 4.5:1), brighter emerald toward
        // the photo, plus a soft light glow top-right. Hues stay on the theme's 155-165 range.
        style={{
          background:
            "radial-gradient(120% 70% at 100% 0%, oklch(0.68 0.15 150 / 0.55), transparent 60%)," +
            "linear-gradient(155deg, oklch(0.36 0.09 165) 0%, oklch(0.46 0.12 160) 45%, oklch(0.58 0.15 152) 100%)",
        }}
      >
        <div className="max-w-md">
          <h2 className="text-3xl font-semibold leading-tight tracking-tight">
            Stok dan laba toko grosir Anda, rapi di satu tempat.
          </h2>
          <p className="mt-3 text-[oklch(0.92_0.04_155)]">
            Catat barang masuk, penjualan, dan kasbon. Lihat untungnya setiap hari.
          </p>
        </div>

        {/* Decorative photo (Pexels, free license): Tima Miroshnichenko, pexels.com/photo/6169053 */}
        <div className="relative mt-8 min-h-0 flex-1 overflow-hidden rounded-xl ring-1 ring-white/15">
          <Image
            src="/auth-hero.jpg"
            alt=""
            fill
            sizes="50vw"
            priority
            className="object-cover object-[center_65%]"
          />
          {/* Green tint so the photo belongs to the panel: stronger at the bottom edge. */}
          <div className="absolute inset-0 bg-[linear-gradient(to_top,oklch(0.36_0.09_165/0.75),oklch(0.46_0.12_160/0.25)_45%,transparent_75%)]" />
          <div className="absolute inset-0 bg-[oklch(0.5_0.12_160/0.12)] mix-blend-color" />
        </div>

              </aside>
    </div>
  );
}
