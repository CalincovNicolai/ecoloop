import { Component, Input } from '@angular/core';

type TextVariant =
  | 'body'
  | 'muted'
  | 'label'
  | 'title'
  | 'metric'
  | 'display'
  | 'h1'
  | 'h2'
  | 'h3'
  | 'h4';
type TextTag = 'p' | 'span' | 'div' | 'h1' | 'h2' | 'h3' | 'h4' | 'h5' | 'h6';

@Component({
  selector: 'app-ui-text',
  standalone: true,
  template: `
    @switch (this.as) {
      @case ('span') {
        <span [class]="textClasses"><ng-content></ng-content></span>
      }
      @case ('div') {
        <div [class]="textClasses"><ng-content></ng-content></div>
      }
      @case ('h1') {
        <h1 [class]="textClasses"><ng-content></ng-content></h1>
      }
      @case ('h2') {
        <h2 [class]="textClasses"><ng-content></ng-content></h2>
      }
      @case ('h3') {
        <h3 [class]="textClasses"><ng-content></ng-content></h3>
      }
      @case ('h4') {
        <h4 [class]="textClasses"><ng-content></ng-content></h4>
      }
      @case ('h5') {
        <h5 [class]="textClasses"><ng-content></ng-content></h5>
      }
      @case ('h6') {
        <h6 [class]="textClasses"><ng-content></ng-content></h6>
      }
      @default {
        <p [class]="textClasses"><ng-content></ng-content></p>
      }
    }
  `,
})
export class TextComponent {
  @Input() as: TextTag = 'p';
  @Input() variant: TextVariant = 'body';
  @Input() extraClass = '';

  protected get textClasses(): string {
    const classes = [this.variantClass];
    if (this.extraClass) {
      classes.push(this.extraClass);
    }
    return classes.join(' ');
  }

  private get variantClass(): string {
    switch (this.variant) {
      case 'muted':
        return 'text-sm text-neutral/60';
      case 'label':
        return 'text-sm font-medium';
      case 'title':
        return 'text-lg font-semibold';
      case 'metric':
        return 'text-xl font-semibold';
      case 'display':
        return 'text-4xl font-bold leading-tight';
      case 'h1':
        return 'text-3xl font-bold leading-tight';
      case 'h2':
        return 'text-2xl font-bold leading-tight';
      case 'h3':
        return 'text-xl font-semibold leading-snug';
      case 'h4':
        return 'text-lg font-semibold leading-snug';
      default:
        return 'text-base';
    }
  }
}
