import type { Binding, ColorMode, PaperSize, ServiceUnit, Sides } from '@/types';

export interface ReportDay {
    day: string;
    orders: number;
    collected: number;
    cancelled: number;
    revenue_paisa: number;
    unpaid_paisa: number;
    /** Recorded on the Expenses page for that day. */
    expenses_paisa?: number;
    /** Revenue collected less expenses. */
    profit_paisa?: number;
}

export interface ReportBreakdown {
    kind: 'document' | 'photo_sheet';
    paper_size: PaperSize;
    color_mode: ColorMode;
    orders: number;
    pages: number;
    amount_paisa: number;
}

export interface Report {
    from: string;
    to: string;
    time_zone: string;
    totals: ReportDay;
    days: ReportDay[];
    breakdown: ReportBreakdown[];
    insights?: ReportInsights;
}

export interface PrintOption {
    paper_size: PaperSize;
    color_mode: ColorMode;
    sides: Sides;
    files: number;
    pages: number;
}

export interface ServiceSale {
    name: string;
    unit: ServiceUnit;
    quantity: number;
    amount_paisa: number;
}

/** Busy hours and popular choices, in the shop's time zone. */
export interface ReportInsights {
    /** Orders placed in each hour of the day, 0 to 23. */
    hours: number[];
    /** Orders placed on each weekday, Sunday first. */
    weekdays: number[];
    options: PrintOption[];
    bindings: { binding: Binding; copies: number }[];
    services: ServiceSale[];
    online: number;
    counter: number;
    discount_paisa: number;
    student_orders: number;
}

export interface PaginatorLink {
    url: string | null;
    label: string;
    page?: number;
    active: boolean;
}

export interface Paginator<T> {
    data: T[];
    current_page: number;
    last_page: number;
    per_page: number;
    total: number;
    from: number | null;
    to: number | null;
    links: PaginatorLink[];
}
