import { CommonModule } from '@angular/common';
import { Component, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { Router } from '@angular/router';

import { AuthService, OrganizationType } from '../../core/auth/auth.service';
import { ButtonComponent } from '../../shared/ui/button/button.component';
import { TabItem, TabsComponent } from '../../shared/ui/tabs/tabs.component';
import { TextComponent } from '../../shared/ui/text/text.component';

@Component({
  selector: 'app-auth-page',
  imports: [CommonModule, ReactiveFormsModule, ButtonComponent, TabsComponent, TextComponent],
  templateUrl: './auth-page.component.html'
})
export class AuthPageComponent {
  protected readonly authMode = signal<'login' | 'register'>('register');
  protected readonly submitting = signal(false);
  protected readonly message = signal<string | null>(null);
  protected readonly authTabs: readonly TabItem[] = [
    { id: 'register', label: 'Create Account' },
    { id: 'login', label: 'Sign In' }
  ];
  protected readonly organizationTypes: OrganizationType[] = [
    'Donor',
    'NGO',
    'Operator',
    'Processor',
    'Farmer'
  ];

  protected readonly registerForm;
  protected readonly loginForm;

  constructor(
    private readonly formBuilder: FormBuilder,
    private readonly authService: AuthService,
    private readonly router: Router
  ) {
    this.registerForm = this.formBuilder.group({
      email: ['', [Validators.required, Validators.email]],
      password: ['', [Validators.required, Validators.minLength(8)]],
      organizationName: ['', [Validators.required, Validators.minLength(2)]],
      organizationType: ['Donor' as OrganizationType, Validators.required]
    });

    this.loginForm = this.formBuilder.group({
      email: ['', [Validators.required, Validators.email]],
      password: ['', [Validators.required, Validators.minLength(8)]]
    });
  }

  protected setMode(mode: 'login' | 'register'): void {
    this.authMode.set(mode);
    this.message.set(null);
  }

  protected onAuthTabChange(tabId: string): void {
    if (tabId === 'login' || tabId === 'register') {
      this.setMode(tabId);
    }
  }

  protected async submitRegister(): Promise<void> {
    if (this.registerForm.invalid) {
      this.registerForm.markAllAsTouched();
      return;
    }

    this.submitting.set(true);
    this.message.set(null);

    try {
      const { email, password, organizationName, organizationType } = this.registerForm.getRawValue();
      const registerPayload = {
        email: email ?? '',
        password: password ?? '',
        organizationName: organizationName ?? '',
        organizationType: (organizationType ?? 'Donor') as OrganizationType
      };

      await this.authService.register(registerPayload);
      await this.authService.login({
        email: registerPayload.email,
        password: registerPayload.password
      });

      await this.router.navigate(['/dashboard']);
    } catch (error) {
      this.message.set(error instanceof Error ? error.message : 'Unable to create your account.');
    } finally {
      this.submitting.set(false);
    }
  }

  protected async submitLogin(): Promise<void> {
    if (this.loginForm.invalid) {
      this.loginForm.markAllAsTouched();
      return;
    }

    this.submitting.set(true);
    this.message.set(null);

    try {
      const { email, password } = this.loginForm.getRawValue();
      await this.authService.login({
        email: email ?? '',
        password: password ?? ''
      });
      await this.router.navigate(['/dashboard']);
    } catch (error) {
      this.message.set(error instanceof Error ? error.message : 'Unable to sign in.');
    } finally {
      this.submitting.set(false);
    }
  }

  protected hasRegisterError(controlName: 'email' | 'password' | 'organizationName'): boolean {
    const control = this.registerForm.controls[controlName];
    return control.invalid && (control.dirty || control.touched);
  }

  protected hasLoginError(controlName: 'email' | 'password'): boolean {
    const control = this.loginForm.controls[controlName];
    return control.invalid && (control.dirty || control.touched);
  }
}
