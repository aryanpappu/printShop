import { Head, router } from '@inertiajs/react';
import AddIcon from '@mui/icons-material/Add';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import CardActionArea from '@mui/material/CardActionArea';
import CardContent from '@mui/material/CardContent';
import Chip from '@mui/material/Chip';
import FormControlLabel from '@mui/material/FormControlLabel';
import Stack from '@mui/material/Stack';
import Switch from '@mui/material/Switch';
import Typography from '@mui/material/Typography';
import { useState } from 'react';
import type { MouseEvent } from 'react';

import AccountDialog from '@/components/accounts/AccountDialog';
import StaffLayout from '@/layouts/StaffLayout';
import { npr } from '@/lib/format';
import type { Shop } from '@/types';
import type { CreditAccountRow } from '@/types/payments';

interface Props {
    shop: Shop;
    accounts: CreditAccountRow[];
    total_owed: number;
    can_manage: boolean;
    bs_today: string;
}

/** Staff/Accounts/Index lists the shop's credit (udharo) accounts and what each owes. */
export default function AccountsIndex({ shop, accounts, total_owed: totalOwed, can_manage: canManage }: Props) {
    const [creating, setCreating] = useState(false);
    const [showClosed, setShowClosed] = useState(false);
    const visible = accounts.filter((a) => showClosed || !a.archived_at);
    const closed = accounts.length - accounts.filter((a) => !a.archived_at).length;

    return (
        <StaffLayout shopName={shop.name}>
            <Head title="Credit accounts" />

            <Stack
                direction={{ xs: 'column', sm: 'row' }}
                spacing={2}
                sx={{ justifyContent: 'space-between', alignItems: { sm: 'flex-end' }, mb: 3 }}
            >
                <Box>
                    <Typography variant="h5" component="h1" sx={{ fontWeight: 700 }}>
                        Credit accounts
                    </Typography>
                    <Typography color="text.secondary">
                        Regular customers who pay later (udharo). Customers owe {npr(totalOwed)} in all.
                    </Typography>
                </Box>
                {canManage && (
                    <Button variant="contained" startIcon={<AddIcon />} onClick={() => setCreating(true)}>
                        New account
                    </Button>
                )}
            </Stack>

            {accounts.length === 0 ? (
                <Card variant="outlined">
                    <CardContent>
                        <Typography color="text.secondary">
                            {canManage
                                ? 'No accounts yet. Open one for a school, office or regular customer who pays at the end of the month.'
                                : 'No accounts yet. Ask the owner to open one.'}
                        </Typography>
                    </CardContent>
                </Card>
            ) : (
                <Stack spacing={1.5}>
                    {visible.map((account) => (
                        <Card key={account.id} variant="outlined" sx={{ opacity: account.archived_at ? 0.6 : 1 }}>
                            <CardActionArea
                                href={`/staff/accounts/${account.id}`}
                                onClick={(event: MouseEvent) => {
                                    event.preventDefault();
                                    router.visit(`/staff/accounts/${account.id}`);
                                }}
                            >
                                <CardContent>
                                    <Stack direction="row" spacing={2} sx={{ justifyContent: 'space-between' }}>
                                        <Box sx={{ minWidth: 0 }}>
                                            <Typography sx={{ fontWeight: 700 }} noWrap>
                                                {account.name}
                                            </Typography>
                                            <Typography variant="body2" color="text.secondary" noWrap>
                                                {[account.organisation, account.phone].filter(Boolean).join(' · ') ||
                                                    'No phone'}
                                            </Typography>
                                            {account.archived_at && (
                                                <Chip size="small" label="Closed" sx={{ mt: 0.5 }} />
                                            )}
                                        </Box>
                                        <Box sx={{ textAlign: 'right', flexShrink: 0 }}>
                                            <Typography
                                                sx={{
                                                    fontWeight: 700,
                                                    color: account.balance_paisa > 0 ? 'error.main' : 'success.main',
                                                }}
                                            >
                                                {account.balance_paisa < 0
                                                    ? `${npr(-account.balance_paisa)} ahead`
                                                    : npr(account.balance_paisa)}
                                            </Typography>
                                            <Typography variant="caption" color="text.secondary">
                                                {account.credit_limit_paisa > 0
                                                    ? `Limit ${npr(account.credit_limit_paisa)}`
                                                    : 'No limit'}
                                            </Typography>
                                        </Box>
                                    </Stack>
                                </CardContent>
                            </CardActionArea>
                        </Card>
                    ))}
                    {closed > 0 && (
                        <FormControlLabel
                            control={<Switch checked={showClosed} onChange={(e) => setShowClosed(e.target.checked)} />}
                            label={`Show closed accounts (${closed})`}
                        />
                    )}
                </Stack>
            )}

            {canManage && <AccountDialog open={creating} onClose={() => setCreating(false)} />}
        </StaffLayout>
    );
}
