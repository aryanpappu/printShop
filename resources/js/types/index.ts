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
}

export interface Upload {
    id: string;
    original_name: string;
    content_type: string;
    size_bytes: number;
    page_count: number;
    kind: 'document' | 'photo';
}

export interface OrderItem {
    id: number;
    upload_id: string;
    kind: 'document' | 'collage_photo';
    copies: number;
    color_mode: ColorMode;
    sides: Sides;
    binding: Binding;
    page_count: number;
    subtotal_paisa: number;
    upload?: Upload;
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
