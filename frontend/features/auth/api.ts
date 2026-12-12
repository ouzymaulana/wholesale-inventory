// Every auth endpoint the frontend calls. Components use these functions and never
// write API paths or snake_case field names themselves. Contract: docs/openapi.yaml.
import { api } from "@/lib/api";

export type RegisterInput = {
  ownerName: string;
  storeName: string;
  email: string;
  password: string;
};

export const authApi = {
  login: (email: string, password: string) => api("/login", { body: { email, password } }),

  register: (input: RegisterInput) =>
    api("/register", {
      body: {
        owner_name: input.ownerName,
        store_name: input.storeName,
        email: input.email,
        password: input.password,
      },
    }),

  resendVerification: (email: string) => api("/verify-email/resend", { body: { email } }),
};
