// Money utility for precise decimal handling using minor units

export class Money {
  private minorUnits: number; // e.g., 12345 for $123.45 (assuming 2 decimals)
  private currency: string;

  constructor(amount: number, currency: string) {
    this.minorUnits = Math.round(amount * 100); // Assume 2 decimal places
    this.currency = currency;
  }

  static fromMinorUnits(minorUnits: number, currency: string): Money {
    const instance = new Money(0, currency);
    instance.minorUnits = minorUnits;
    return instance;
  }

  static fromString(amountStr: string, currency: string): Money {
    const amount = parseFloat(amountStr);
    return new Money(amount, currency);
  }

  getMinorUnits(): number {
    return this.minorUnits;
  }

  getCurrency(): string {
    return this.currency;
  }

  toNumber(): number {
    return this.minorUnits / 100;
  }

  toString(): string {
    return `${this.toNumber()} ${this.currency}`;
  }

  format(locale: string = 'en-US'): string {
    return new Intl.NumberFormat(locale, {
      style: 'currency',
      currency: this.currency,
    }).format(this.toNumber());
  }

  add(other: Money): Money {
    if (this.currency !== other.currency) {
      throw new Error('Cannot add different currencies');
    }
    return Money.fromMinorUnits(this.minorUnits + other.minorUnits, this.currency);
  }

  subtract(other: Money): Money {
    if (this.currency !== other.currency) {
      throw new Error('Cannot subtract different currencies');
    }
    return Money.fromMinorUnits(this.minorUnits - other.minorUnits, this.currency);
  }

  multiply(factor: number): Money {
    return Money.fromMinorUnits(Math.round(this.minorUnits * factor), this.currency);
  }

  // Convert to group currency using exchange rate (scaled by 1e6)
  convertToGroupCurrency(groupCurrency: string, exchangeRate: number): Money {
    if (this.currency === groupCurrency) {
      return this;
    }
    const convertedMinor = Math.round((this.minorUnits * exchangeRate) / 1000000);
    return Money.fromMinorUnits(convertedMinor, groupCurrency);
  }
}

// Utility functions
export const formatMoney = (minorUnits: number, currency: string, locale: string = 'en-US'): string => {
  return Money.fromMinorUnits(minorUnits, currency).format(locale);
};

export const parseMoney = (amountStr: string, currency: string): number => {
  return Money.fromString(amountStr, currency).getMinorUnits();
};