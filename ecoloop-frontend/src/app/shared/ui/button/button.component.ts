import { Component, EventEmitter, Input, Output } from '@angular/core';

type ButtonVariant = 'default' | 'primary' | 'outline' | 'ghost' | 'neutral';
type ButtonSize = 'xs' | 'sm' | 'md' | 'lg';

@Component({
  selector: 'app-ui-button',
  standalone: true,
  template: `
    <button
      [attr.type]="type"
      [disabled]="disabled || loading"
      [class]="buttonClasses"
      (click)="onClick($event)"
    >
      @if (iconLeft && !loading) {
        <i [class]="iconLeft" aria-hidden="true"></i>
      }
      @if (loading) {
        <span class="loading loading-spinner loading-sm"></span>
      }
      <ng-content></ng-content>
      @if (iconRight && !loading) {
        <i [class]="iconRight" aria-hidden="true"></i>
      }
    </button>
  `
})
export class ButtonComponent {
  @Input() variant: ButtonVariant = 'default';
  @Input() size: ButtonSize = 'md';
  @Input() type: 'button' | 'submit' | 'reset' = 'button';
  @Input() disabled = false;
  @Input() loading = false;
  @Input() fullWidth = false;
  @Input() iconLeft = '';
  @Input() iconRight = '';
  @Input() extraClass = '';

  @Output() buttonClick = new EventEmitter<MouseEvent>();

  protected get buttonClasses(): string {
    const classes = ['btn', 'inline-flex', 'items-center', 'gap-2', this.variantClass, this.sizeClass];

    if (this.fullWidth) {
      classes.push('w-full');
    }

    if (this.extraClass) {
      classes.push(this.extraClass);
    }

    return classes.join(' ');
  }

  protected onClick(event: MouseEvent): void {
    this.buttonClick.emit(event);
  }

  private get variantClass(): string {
    switch (this.variant) {
      case 'primary':
        return 'btn-app-primary';
      case 'outline':
        return 'btn-outline';
      case 'ghost':
        return 'btn-ghost';
      case 'neutral':
        return 'btn-neutral';
      default:
        return '';
    }
  }

  private get sizeClass(): string {
    switch (this.size) {
      case 'xs':
        return 'btn-xs';
      case 'sm':
        return 'btn-sm';
      case 'lg':
        return 'btn-lg';
      default:
        return '';
    }
  }
}
