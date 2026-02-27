import { Component } from '@angular/core';
import { Router } from '@angular/router';

import { AuthService } from '../../core/auth/auth.service';
import { ButtonComponent } from '../../shared/ui/button/button.component';
import { TextComponent } from '../../shared/ui/text/text.component';

@Component({
  selector: 'app-dashboard-page',
  imports: [ButtonComponent, TextComponent],
  templateUrl: './dashboard-page.component.html'
})
export class DashboardPageComponent {
  constructor(
    private readonly authService: AuthService,
    private readonly router: Router
  ) {}

  protected get user() {
    return this.authService.decodeToken();
  }

  protected async signOut(): Promise<void> {
    this.authService.logout();
    await this.router.navigate(['/auth']);
  }
}
