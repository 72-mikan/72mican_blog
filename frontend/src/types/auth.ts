export type LoginResponse = {
  session_token: string;
  expires_at: string;
  user: { id: string; display_name: string };
};

export type AdminMe = {
  id: string;
  email: string;
  display_name: string;
  session_expires_at: string;
};
