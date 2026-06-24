// src/utils/jwt.ts
import { jwtDecode } from "jwt-decode";
import type { User } from '../types/auth';

export function parseJwt(token: string): User | null {
  try {
    return jwtDecode<User>(token);
  } catch (e) {
    return null;
  }
}