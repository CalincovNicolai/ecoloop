import { Component, EventEmitter, Input, Output } from '@angular/core';

export type TabSize = 'xs' | 'sm' | 'md' | 'lg' | 'xl';
export type TabAppearance = 'default' | 'box' | 'border' | 'lift';

export interface TabItem {
  id: string;
  label: string;
  disabled?: boolean;
}

@Component({
  selector: 'app-ui-tabs',
  standalone: true,
  template: `
    <div role="tablist" [class]="tabListClasses">
      @for (tab of tabs; track tab.id) {
        <button
          role="tab"
          type="button"
          class="tab"
          [class.tab-active]="tab.id === activeId"
          [class.tab-disabled]="tab.disabled"
          [class.flex-1]="equalWidth"
          [attr.aria-selected]="tab.id === activeId"
          [disabled]="tab.disabled"
          (click)="selectTab(tab.id)"
        >
          {{ tab.label }}
        </button>
      }
    </div>
  `
})
export class TabsComponent {
  @Input() tabs: readonly TabItem[] = [];
  @Input() activeId = '';
  @Input() size: TabSize = 'md';
  @Input() appearance: TabAppearance = 'box';
  @Input() equalWidth = true;
  @Input() extraClass = '';

  @Output() tabChange = new EventEmitter<string>();

  protected get tabListClasses(): string {
    const classes = ['tabs', this.sizeClass, this.appearanceClass];
    if (this.extraClass) {
      classes.push(this.extraClass);
    }
    return classes.join(' ');
  }

  protected selectTab(tabId: string): void {
    if (tabId === this.activeId) {
      return;
    }
    this.tabChange.emit(tabId);
  }

  private get sizeClass(): string {
    switch (this.size) {
      case 'xs':
        return 'tabs-xs';
      case 'sm':
        return 'tabs-sm';
      case 'lg':
        return 'tabs-lg';
      case 'xl':
        return 'tabs-xl';
      default:
        return 'tabs-md';
    }
  }

  private get appearanceClass(): string {
    switch (this.appearance) {
      case 'border':
        return 'tabs-border';
      case 'lift':
        return 'tabs-lift';
      case 'box':
        return 'tabs-box';
      default:
        return '';
    }
  }
}
