export type PaperSize = 'A4' | 'A3' | 'LEGAL';
export type ColorMode = 'BW' | 'COLOR';
export type Sides = 'SINGLE' | 'DOUBLE';
export type Binding = 'NONE' | 'STAPLE' | 'SPIRAL' | 'HARD';
export type OrderMode = 'UNIFORM' | 'PER_FILE';
export type OrderStatus = 'PENDING' | 'PRINTING' | 'READY' | 'COLLECTED' | 'CANCELLED';
export type PaymentStatus = 'UNPAID' | 'PAID';

export interface Shop {
    id: number;
    slug: string;
    name: string;
    address: string;
    phone: string;
    accepting_orders: boolean | null;
    collage_sheet_fee: number;
    /** A self-signed-up shop is pending until a platform admin approves it. */
    status?: ShopStatus;
    /** The owner's Google Maps link for the shop, if any. */
    map_url?: string | null;
    /** Price of a set of 8 passport-size photos; null when not offered. */
    pp_set_paisa?: number | null;
}

export interface PagePrice {
    paper_size: PaperSize;
    color_mode: ColorMode;
    sides: Sides;
    price_per_page: number;
}

export interface BindingPrice {
    binding: Exclude<Binding, 'NONE'>;
    price: number;
}

export interface Prices {
    pages: PagePrice[];
    bindings: BindingPrice[];
    collage_sheet_fee: number;
    /** The shop's bulk tiers and student rate (see lib/pricing orderDiscount). */
    discounts?: Discounts;
}

export interface DiscountTier {
    min_pages: number;
    percent: number;
}

export interface Discounts {
    tiers: DiscountTier[];
    student_percent: number;
}

export type DiscountKind = 'bulk' | 'student';
export type ShopStatus = 'pending' | 'active' | 'suspended';

export interface Upload {
    id: string;
    original_name: string;
    content_type: string;
    size_bytes: number;
    page_count: number;
    kind: 'document' | 'photo';
    /** Word/PowerPoint files are converting until their PDF is ready. */
    status?: UploadStatus;
    /** Why a conversion failed, for the customer. */
    failure?: string | null;
}

export type UploadStatus = 'ready' | 'converting' | 'failed';

export interface OrderItem {
    id: number;
    upload_id: string;
    kind: 'document' | 'collage_photo' | 'pp_photo';
    /** Sheets, for a pp_photo item. */
    copies: number;
    color_mode: ColorMode;
    sides: Sides;
    binding: Binding;
    page_count: number;
    subtotal_paisa: number;
    upload?: Upload;
    /** Pages the customer chose, such as "1-5, 8"; null means every page. */
    page_range?: string | null;
    /** 8 or 16 on a passport-size photo sheet. */
    photos_per_sheet?: number | null;
}

export interface Order {
    id: string;
    shop_id: number;
    code: string;
    customer_name: string;
    customer_phone: string;
    paper_size: PaperSize;
    mode: OrderMode;
    note: string | null;
    status: OrderStatus;
    payment_status: PaymentStatus;
    payment_method: string;
    collage_sheets: number;
    collage_paisa: number;
    total_paisa: number;
    created_at: string;
    updated_at: string;
    shop?: Shop;
    items?: OrderItem[];
    /** online for QR orders, counter for walk-in orders staff enter. */
    source?: OrderSource;
    /** Non-print services on the order, such as lamination. */
    service_lines?: OrderServiceLine[];
    /** The customer got the student rate: staff check their ID. */
    student?: boolean;
    discount_kind?: DiscountKind | null;
    discount_percent?: number;
    /** Already taken off total_paisa. */
    discount_paisa?: number;
    /** The language the order was placed in; its "ready" SMS uses it. */
    locale?: 'en' | 'ne';
    /** When the customer tapped "I've paid" after scanning the shop's QR. */
    payment_claimed_at?: string | null;
    paid_at?: string | null;
    /** The bill number in its Nepali fiscal year, given when first printed. */
    bill_number?: number | null;
    bill_fiscal_year?: string | null;
    bill_issued_at?: string | null;
    /** The credit (udharo) account the order was charged to. */
    credit_account_id?: number | null;
}

export interface PrintSettings {
    copies: number;
    color_mode: ColorMode;
    sides: Sides;
    binding: Binding;
}

export type OrderSource = 'online' | 'counter';
export type ServiceUnit = 'page' | 'piece' | 'set' | 'photo' | 'hour' | 'form';

export interface Service {
    id: number;
    shop_id: number;
    name: string;
    unit: ServiceUnit;
    price_paisa: number;
    active: boolean;
    sort_order: number;
}

/** A service on an order, with the name and price copied when it was placed. */
export interface OrderServiceLine {
    id: number;
    service_id: number | null;
    name: string;
    unit: ServiceUnit;
    unit_paisa: number;
    quantity: number;
    subtotal_paisa: number;
}

/** When the shop opens next (see support/hours). */
export interface ShopOpening {
    date: string;
    weekday: string;
    /** "09:30", in Nepal time. */
    time: string;
    in_days: number;
}

export interface ShopClosure {
    from: string;
    to: string;
    note: string;
}

export interface ShopHoursStatus {
    configured: boolean;
    open_now: boolean;
    closes_at?: string;
    next_open: ShopOpening | null;
    closure: ShopClosure | null;
}

export interface ShopWeekDay {
    weekday: string;
    opens?: string;
    closes?: string;
    closed: boolean;
}

/** What the customer pages show about the shop's opening hours. */
export interface ShopHours {
    status: ShopHoursStatus;
    week: ShopWeekDay[];
    closures: ShopClosure[];
    map_url: string | null;
}

/** The PP photo sheet layouts the order page may offer. */
export interface PPPhotoOptions {
    per_sheet: number[];
    max_sheets: number;
    photos_per_set: number;
    width_mm: number;
    height_mm: number;
    max_page_range_length: number;
}
