// Mirrors backend/app/modules/account/dto (Google sign-in only).
export type TUser = { id: string; name: string; email: string; avatar_url: string; is_admin: boolean };
export type TMe = { user: TUser | null; google_enabled: boolean };
