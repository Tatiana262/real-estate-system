export interface RegisterRequest {
    email: string;
    password: string;
    is_admin: boolean;
  }
  
  export interface LoginRequest {
    email: string;
    password: string;
  }
  
  export interface AuthResponse {
    access_token: string;
  }
  
  export type UserRole = 'user' | 'admin';
  
  export interface User {
    user_id: string;
    email: string;
    role: UserRole;
  }