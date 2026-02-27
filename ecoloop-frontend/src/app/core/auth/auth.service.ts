import { HttpClient } from '@angular/common/http';
import { Injectable } from '@angular/core';
import { firstValueFrom } from 'rxjs';

export type OrganizationType = 'Donor' | 'NGO' | 'Operator' | 'Processor' | 'Farmer';

export interface RegisterPayload {
  email: string;
  password: string;
  organizationName: string;
  organizationType: OrganizationType;
}

export interface LoginPayload {
  email: string;
  password: string;
}

interface LoginResponse {
  token: string;
}

interface ApiErrorResponse {
  error?: string;
}

interface TokenPayload {
  sub: string;
  role: 'ORG_ADMIN';
  organization_name: string;
  organization_type: OrganizationType;
  exp: number;
  iat: number;
}

@Injectable({ providedIn: 'root' })
export class AuthService {
  private readonly tokenStorageKey = 'ecoloop.auth.token';

  constructor(private readonly http: HttpClient) {}

  async register(payload: RegisterPayload): Promise<void> {
    try {
      await firstValueFrom(
        this.http.post('/auth/register', {
          email: payload.email.trim().toLowerCase(),
          password: payload.password,
          organization_name: payload.organizationName.trim(),
          organization_type: payload.organizationType
        })
      );
    } catch (error) {
      throw new Error(this.extractErrorMessage(error, 'Unable to create your account.'));
    }
  }

  async login(payload: LoginPayload): Promise<string> {
    try {
      const response = await firstValueFrom(
        this.http.post<LoginResponse>('/auth/login', {
          email: payload.email.trim().toLowerCase(),
          password: payload.password
        })
      );

      if (!response?.token) {
        throw new Error('Authentication token is missing from server response.');
      }

      this.writeToken(response.token);
      return response.token;
    } catch (error) {
      throw new Error(this.extractErrorMessage(error, 'Unable to sign in.'));
    }
  }

  logout(): void {
    localStorage.removeItem(this.tokenStorageKey);
  }

  get token(): string | null {
    return localStorage.getItem(this.tokenStorageKey);
  }

  isAuthenticated(): boolean {
    return Boolean(this.token);
  }

  decodeToken(): TokenPayload | null {
    const token = this.token;
    if (!token) {
      return null;
    }

    const parts = token.split('.');
    if (parts.length !== 3) {
      return null;
    }

    try {
      const payloadString = new TextDecoder().decode(this.decodeBase64Url(parts[1]));
      return JSON.parse(payloadString) as TokenPayload;
    } catch {
      return null;
    }
  }

  private writeToken(token: string): void {
    localStorage.setItem(this.tokenStorageKey, token);
  }

  private decodeBase64Url(input: string): Uint8Array {
    const padded = `${input}${'='.repeat((4 - (input.length % 4 || 4)) % 4)}`
      .replace(/-/g, '+')
      .replace(/_/g, '/');
    const binary = atob(padded);
    return Uint8Array.from(binary, (char) => char.charCodeAt(0));
  }

  private extractErrorMessage(error: unknown, fallback: string): string {
    const maybeHttpError = error as { error?: ApiErrorResponse };
    const message = maybeHttpError?.error?.error;
    return typeof message === 'string' && message.length > 0 ? message : fallback;
  }
}
