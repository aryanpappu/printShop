import { useForm } from '@inertiajs/react';
import Button from '@mui/material/Button';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogTitle from '@mui/material/DialogTitle';
import FormControlLabel from '@mui/material/FormControlLabel';
import InputAdornment from '@mui/material/InputAdornment';
import Stack from '@mui/material/Stack';
import Switch from '@mui/material/Switch';
import TextField from '@mui/material/TextField';
import { useState } from 'react';
import type { FormEvent } from 'react';

import { parseRupees, rupeesInput } from '@/lib/counter';
import type { CreditAccount } from '@/types/payments';

interface Props {
    open: boolean;
    onClose: () => void;
    /** The account to change, or none to open a new one. */
    account?: CreditAccount | null;
}

/** AccountDialog opens a credit account, or changes or closes one. Owners only. */
export default function AccountDialog({ open, onClose, account = null }: Props) {
    const form = useForm({
        name: account?.name ?? '',
        phone: account?.phone ?? '',
        organisation: account?.organisation ?? '',
        credit_limit_paisa: account?.credit_limit_paisa ?? 0,
        notes: account?.notes ?? '',
        archived: Boolean(account?.archived_at),
    });
    const [limit, setLimit] = useState(account?.credit_limit_paisa ? rupeesInput(account.credit_limit_paisa) : '');
    const [limitError, setLimitError] = useState('');

    const submit = (event: FormEvent) => {
        event.preventDefault();
        const paisa = limit.trim() === '' ? 0 : parseRupees(limit);
        if (paisa === null) {
            setLimitError('Enter the limit in rupees, such as 5000.');
            return;
        }
        setLimitError('');
        form.transform((data) => ({ ...data, credit_limit_paisa: paisa }));
        const options = { preserveScroll: true, onSuccess: () => onClose() };
        if (account) form.put(`/staff/accounts/${account.id}`, options);
        else
            form.post('/staff/accounts', {
                ...options,
                onSuccess: () => {
                    form.reset();
                    setLimit('');
                    onClose();
                },
            });
    };

    return (
        <Dialog open={open} onClose={onClose} fullWidth maxWidth="xs" aria-labelledby="account-dialog-title">
            <form onSubmit={submit} noValidate>
                <DialogTitle id="account-dialog-title">{account ? 'Change account' : 'New credit account'}</DialogTitle>
                <DialogContent>
                    <Stack spacing={2} sx={{ pt: 1 }}>
                        <TextField
                            label="Name"
                            required
                            autoFocus
                            value={form.data.name}
                            onChange={(e) => form.setData('name', e.target.value)}
                            error={Boolean(form.errors.name)}
                            helperText={form.errors.name}
                            slotProps={{ htmlInput: { maxLength: 100 } }}
                        />
                        <TextField
                            label="Phone"
                            type="tel"
                            value={form.data.phone}
                            onChange={(e) => form.setData('phone', e.target.value)}
                            error={Boolean(form.errors.phone)}
                            helperText={form.errors.phone}
                            slotProps={{ htmlInput: { maxLength: 20 } }}
                        />
                        <TextField
                            label="Organisation (optional)"
                            placeholder="School, office or business"
                            value={form.data.organisation}
                            onChange={(e) => form.setData('organisation', e.target.value)}
                            error={Boolean(form.errors.organisation)}
                            helperText={form.errors.organisation}
                            slotProps={{ htmlInput: { maxLength: 100 } }}
                        />
                        <TextField
                            label="Credit limit"
                            inputMode="decimal"
                            value={limit}
                            onChange={(e) => setLimit(e.target.value)}
                            error={Boolean(limitError || form.errors.credit_limit_paisa)}
                            helperText={
                                limitError ||
                                form.errors.credit_limit_paisa ||
                                'Leave empty for no limit. Charges over the limit are refused.'
                            }
                            slotProps={{
                                input: { startAdornment: <InputAdornment position="start">Rs</InputAdornment> },
                            }}
                        />
                        <TextField
                            label="Notes"
                            multiline
                            minRows={2}
                            value={form.data.notes}
                            onChange={(e) => form.setData('notes', e.target.value)}
                            error={Boolean(form.errors.notes)}
                            helperText={form.errors.notes}
                            slotProps={{ htmlInput: { maxLength: 1000 } }}
                        />
                        {account && (
                            <FormControlLabel
                                control={
                                    <Switch
                                        checked={form.data.archived}
                                        onChange={(e) => form.setData('archived', e.target.checked)}
                                    />
                                }
                                label="Closed: no new charges"
                            />
                        )}
                    </Stack>
                </DialogContent>
                <DialogActions sx={{ px: 3, pb: 2 }}>
                    <Button color="inherit" onClick={onClose}>
                        Cancel
                    </Button>
                    <Button type="submit" variant="contained" disabled={form.processing}>
                        Save
                    </Button>
                </DialogActions>
            </form>
        </Dialog>
    );
}
