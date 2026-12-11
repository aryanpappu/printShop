import ChatIcon from '@mui/icons-material/Chat';
import WhatsAppIcon from '@mui/icons-material/WhatsApp';
import Button from '@mui/material/Button';
import Stack from '@mui/material/Stack';

import { t } from '@/i18n';
import { customerMessage, mobileNumber, viberLink, whatsAppLink } from '@/lib/counter';
import type { Order } from '@/types';

/**
 * Opens WhatsApp or Viber on the staff member's own phone with a message to
 * the customer already written, which costs the shop nothing. Shown only for
 * a Nepali mobile number.
 */
export default function ContactCustomer({
    order,
    shopName,
    size = 'small',
}: {
    order: Order;
    shopName: string;
    size?: 'small' | 'medium';
}) {
    const number = mobileNumber(order.customer_phone);
    if (!number) return null;

    const text = customerMessage(order, shopName);

    return (
        <Stack direction="row" spacing={1} useFlexGap sx={{ flexWrap: 'wrap' }}>
            <Button
                size={size}
                variant="outlined"
                color="success"
                startIcon={<WhatsAppIcon />}
                href={whatsAppLink(number, text)}
                target="_blank"
                rel="noopener noreferrer"
                title={t('contact.whatsapp_tip')}
            >
                {size === 'small' ? 'WhatsApp' : t('contact.send_whatsapp')}
            </Button>
            <Button
                size={size}
                variant="outlined"
                startIcon={<ChatIcon />}
                href={viberLink(number, text)}
                title={t('contact.viber_tip')}
                sx={{ color: '#665cac', borderColor: 'rgba(102, 92, 172, 0.5)' }}
            >
                {size === 'small' ? 'Viber' : t('contact.send_viber')}
            </Button>
        </Stack>
    );
}
