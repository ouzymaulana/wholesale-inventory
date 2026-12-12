"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { HttpStatusCode } from "@/constants/status-code";
import { AppPath, AuthPath } from "@/constants/url-path";
import { authApi } from "@/features/auth/api";
import { ApiError } from "@/lib/api";

// Client-side checks are only for the user's comfort; Go validates again.
const schema = z.object({
  email: z.email("Format email tidak valid"),
  password: z.string().min(1, "Password wajib diisi"),
});
type Values = z.infer<typeof schema>;

export function LoginForm() {
  const router = useRouter();
  const [error, setError] = useState<string | null>(null);
  // Set when Go answers 403: correct password, but the email is not verified yet.
  const [unverifiedEmail, setUnverifiedEmail] = useState<string | null>(null);
  const [resendInfo, setResendInfo] = useState<string | null>(null);

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<Values>({ resolver: zodResolver(schema) });

  async function onSubmit(values: Values) {
    setError(null);
    setUnverifiedEmail(null);
    setResendInfo(null);
    try {
      await authApi.login(values.email, values.password);
      router.push(AppPath.DASHBOARD);
    } catch (e) {
      if (!(e instanceof ApiError)) throw e;
      setError(e.message); // 401, 403, 429 and 500 all carry a message meant for the user
      if (e.status === HttpStatusCode.FORBIDDEN) setUnverifiedEmail(values.email);
    }
  }

  async function resend() {
    if (!unverifiedEmail) return;
    try {
      await authApi.resendVerification(unverifiedEmail);
      setResendInfo("Email konfirmasi sudah dikirim ulang. Cek kotak masuk Anda.");
    } catch (e) {
      if (!(e instanceof ApiError)) throw e;
      setResendInfo(e.message);
    }
  }

  return (
    <div className="space-y-8">
      <div className="space-y-1.5">
        <h1 className="text-2xl font-semibold tracking-tight">Masuk ke akun</h1>
        <p className="text-sm text-muted-foreground">Kelola stok dan laba toko Anda.</p>
      </div>

      <form onSubmit={handleSubmit(onSubmit)} noValidate className="space-y-5">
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
          <div className="flex items-center justify-between">
            <Label htmlFor="password">Password</Label>
            <Link
              href={AuthPath.FORGOT_PASSWORD}
              className="text-sm font-medium text-primary hover:underline"
            >
              Lupa password?
            </Link>
          </div>
          <Input
            id="password"
            type="password"
            autoComplete="current-password"
            className="h-10"
            aria-invalid={!!errors.password}
            aria-describedby={errors.password ? "password-error" : undefined}
            {...register("password")}
          />
          {errors.password && (
            <p id="password-error" className="text-sm text-destructive">
              {errors.password.message}
            </p>
          )}
        </div>

        {error && (
          <div
            role="alert"
            className="space-y-2 rounded-lg border border-destructive/30 bg-destructive/5 px-3 py-2.5 text-sm text-destructive"
          >
            <p>{error}</p>
            {unverifiedEmail && (
              <button
                type="button"
                onClick={resend}
                className="font-medium text-primary underline-offset-4 hover:underline"
              >
                Kirim ulang email konfirmasi
              </button>
            )}
          </div>
        )}
        {resendInfo && (
          <p role="status" className="text-sm text-muted-foreground">
            {resendInfo}
          </p>
        )}

        <Button type="submit" className="h-10 w-full" disabled={isSubmitting}>
          {isSubmitting ? "Memproses..." : "Masuk"}
        </Button>
      </form>

      <p className="text-center text-sm text-muted-foreground">
        Belum punya akun?{" "}
        <Link href={AuthPath.REGISTER} className="font-medium text-primary hover:underline">
          Daftar gratis
        </Link>
      </p>
    </div>
  );
}
