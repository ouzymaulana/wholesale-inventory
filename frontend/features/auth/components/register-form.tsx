"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import Link from "next/link";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { AuthPath } from "@/constants/url-path";
import { authApi } from "@/features/auth/api";
import { ApiError } from "@/lib/api";

// Client-side checks are only for the user's comfort; Go validates again.
// Limits mirror the backend: names 1-100 characters, password 8-72 characters.
const schema = z.object({
  ownerName: z
    .string()
    .trim()
    .min(1, "Nama pemilik wajib diisi")
    .max(100, "Nama pemilik maksimal 100 karakter"),
  storeName: z
    .string()
    .trim()
    .min(1, "Nama toko wajib diisi")
    .max(100, "Nama toko maksimal 100 karakter"),
  email: z.email("Format email tidak valid"),
  password: z
    .string()
    .min(8, "Password minimal 8 karakter")
    .max(72, "Password maksimal 72 karakter"),
});
type Values = z.infer<typeof schema>;

export function RegisterForm() {
  const [error, setError] = useState<string | null>(null);
  // Set after 201: the account exists but must be confirmed from the email first.
  const [registeredEmail, setRegisteredEmail] = useState<string | null>(null);

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<Values>({ resolver: zodResolver(schema) });

  async function onSubmit(values: Values) {
    setError(null);
    try {
      await authApi.register(values);
      setRegisteredEmail(values.email);
    } catch (e) {
      if (!(e instanceof ApiError)) throw e;
      setError(e.message); // 400, 409 (email already registered), 429, 500
    }
  }

  if (registeredEmail) {
    return (
      <div className="space-y-6" role="status">
        <div className="space-y-1.5">
          <h1 className="text-2xl font-semibold tracking-tight">Cek email Anda</h1>
          <p className="text-sm text-muted-foreground">
            Kami mengirim link konfirmasi ke{" "}
            <span className="font-medium text-foreground">{registeredEmail}</span>. Buka link itu
            untuk mengaktifkan akun, lalu masuk.
          </p>
        </div>
        <Button render={<Link href={AuthPath.LOGIN} />} className="h-10 w-full">
          Ke halaman masuk
        </Button>
      </div>
    );
  }

  return (
    <div className="space-y-8">
      <div className="space-y-1.5">
        <h1 className="text-2xl font-semibold tracking-tight">Daftar akun Anda</h1>
        <p className="text-sm text-muted-foreground">Kelola stok dan laba toko Anda.</p>
      </div>

      <form onSubmit={handleSubmit(onSubmit)} noValidate className="space-y-5">
        <div className="space-y-2">
          <Label htmlFor="ownerName">Nama pemilik</Label>
          <Input
            id="ownerName"
            type="text"
            autoComplete="name"
            placeholder="Budi Santoso"
            className="h-10"
            aria-invalid={!!errors.ownerName}
            aria-describedby={errors.ownerName ? "ownerName-error" : undefined}
            {...register("ownerName")}
          />
          {errors.ownerName && (
            <p id="ownerName-error" className="text-sm text-destructive">
              {errors.ownerName.message}
            </p>
          )}
        </div>

        <div className="space-y-2">
          <Label htmlFor="storeName">Nama toko</Label>
          <Input
            id="storeName"
            type="text"
            autoComplete="organization"
            placeholder="Grosir Makmur"
            className="h-10"
            aria-invalid={!!errors.storeName}
            aria-describedby={errors.storeName ? "storeName-error" : undefined}
            {...register("storeName")}
          />
          {errors.storeName && (
            <p id="storeName-error" className="text-sm text-destructive">
              {errors.storeName.message}
            </p>
          )}
        </div>

        <div className="space-y-2">
          <Label htmlFor="email">Email</Label>
          <Input
            id="email"
            type="email"
            autoComplete="email"
            placeholder="nama@toko.com"
            className="h-10"
            aria-invalid={!!errors.email}
            aria-describedby={errors.email ? "email-error" : undefined}
            {...register("email")}
          />
          {errors.email && (
            <p id="email-error" className="text-sm text-destructive">
              {errors.email.message}
            </p>
          )}
        </div>

        <div className="space-y-2">
          <Label htmlFor="password">Password</Label>
          <Input
            id="password"
            type="password"
            autoComplete="new-password"
            className="h-10"
            aria-invalid={!!errors.password}
            aria-describedby="password-hint"
            {...register("password")}
          />
          <p
            id="password-hint"
            className={errors.password ? "text-sm text-destructive" : "text-sm text-muted-foreground"}
          >
            {errors.password?.message ?? "Minimal 8 karakter."}
          </p>
        </div>

        {error && (
          <p
            role="alert"
            className="rounded-lg border border-destructive/30 bg-destructive/5 px-3 py-2.5 text-sm text-destructive"
          >
            {error}
          </p>
        )}

        <Button type="submit" className="h-10 w-full" disabled={isSubmitting}>
          {isSubmitting ? "Memproses..." : "Daftar"}
        </Button>
      </form>

      <p className="text-center text-sm text-muted-foreground">
        Sudah punya akun?{" "}
        <Link href={AuthPath.LOGIN} className="font-medium text-primary hover:underline">
          Masuk
        </Link>
      </p>
    </div>
  );
}
