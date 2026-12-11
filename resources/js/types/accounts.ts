import type { Shop } from '@/types';

export type Role = 'owner' | 'staff';

export interface Account {
    id: number;
    shop_id: number | null;
    role: Role;
    name: string;
    email: string;
    super_admin: boolean;
    created_at: string;
}

export interface ShopSummary extends Shop {
    orders_count: number;
    open_orders_count: number;
    members_count: number;
    created_at: string;
    // The shop's public order page, built on the server from APP_URL.
    order_url?: string;
}
