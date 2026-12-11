import { translatedLabels } from '@/lib/format';
import type { Order } from '@/types';

/** How a payment was taken. */
export type PaymentMethod = 'COUNTER' | 'CASH' | 'FONEPAY' | 'BANK' | 'ESEWA' | 'KHALTI' | 'ACCOUNT';

/** Ways staff can record a payment by hand. */
export type ManualPaymentMethod = 'CASH' | 'FONEPAY' | 'BANK';

export const paymentMethodLabels: Record<string, string> = translatedLabels<PaymentMethod>({
    COUNTER: 'method.COUNTER',
    CASH: 'method.CASH',
    FONEPAY: 'method.FONEPAY',
    BANK: 'method.BANK',
    ESEWA: 'method.ESEWA',
    KHALTI: 'method.KHALTI',
    ACCOUNT: 'method.ACCOUNT',
});

/** What the customer's order page offers for paying (handlers/payments). */
export interface CustomerPayment {
    payable: boolean;
    qr: boolean;
    qr_url: string;
    claimed_at: string | null;
    esewa: boolean;
    khalti: boolean;
    /** An online payment was started in the last hour and isn't settled yet. */
    checking: boolean;
    method: string;
    receipt_url: string;
}

/** The outcome of a payment, flashed back to the customer's order page. */
export type PaymentNotice =
    | 'claimed'
    | 'paid'
    | 'already_done'
    | 'duplicate'
    | 'pending'
    | 'failed'
    | 'mismatch'
    | 'unconfirmed';

export interface AccountOption {
    id: number;
    name: string;
    organisation: string;
    balance_paisa: number;
    credit_limit_paisa: number;
}

export interface OnlinePayment {
    id: string;
    provider: 'esewa' | 'khalti';
    reference: string;
    provider_ref: string | null;
    amount_paisa: number;
    status: 'initiated' | 'completed' | 'failed' | 'duplicate';
    completed_at: string | null;
    created_at: string;
}

/** The payment section of the staff order page (actions.StaffPayment). */
export interface StaffPayment {
    account: AccountOption | null;
    accounts: AccountOption[];
    attempts: OnlinePayment[];
    methods: ManualPaymentMethod[];
}

/** The shop's payment and receipt settings (handlers/paymentsettings). */
export interface PaymentSettingsProps {
    pan_number: string;
    vat_registered: boolean;
    has_qr: boolean;
    qr_url: string;
    esewa_enabled: boolean;
    khalti_enabled: boolean;
    /** The platform has eSewa or Khalti set up, so the shop may switch it on. */
    esewa_available: boolean;
    khalti_available: boolean;
    sandbox: boolean;
}

export interface NepaliDay {
    ad: string;
    bs: string;
    bs_long: string;
}

export interface Receipt {
    shop: { name: string; address: string; phone: string; pan_number: string; vat_registered: boolean };
    order: Order;
    bill_number: string;
    issued: NepaliDay;
    issued_at: string;
    placed: NepaliDay;
    vat_paisa: number;
    taxable_paisa: number;
    account_name: string;
    cancelled: boolean;
}

export interface CreditAccount {
    id: number;
    shop_id: number;
    name: string;
    phone: string;
    organisation: string;
    credit_limit_paisa: number;
    notes: string | null;
    archived_at: string | null;
    created_at: string;
}

export interface CreditAccountRow extends CreditAccount {
    balance_paisa: number;
}

export interface StatementLine {
    id: number;
    kind: 'charge' | 'payment' | 'reversal';
    amount_paisa: number;
    method: string;
    note: string;
    order_id: string | null;
    created_at: string;
    day: NepaliDay;
    order_code: string;
    balance_paisa: number;
}

export interface Statement {
    year: number;
    month: number;
    month_name: string;
    from: string;
    to: string;
    opening_paisa: number;
    charges_paisa: number;
    payments_paisa: number;
    closing_paisa: number;
    lines: StatementLine[];
    previous_month: string;
    next_month: string;
    current_month: string;
}
