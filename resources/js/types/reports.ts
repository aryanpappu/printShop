import type { ColorMode, PaperSize } from '@/types';

export interface ReportDay {
    day: string;
    orders: number;
    collected: number;
    cancelled: number;
    revenue_paisa: number;
    unpaid_paisa: number;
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
