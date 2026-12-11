import { Head, router, useForm } from '@inertiajs/react';
import AddIcon from '@mui/icons-material/Add';
import DeleteOutlineIcon from '@mui/icons-material/DeleteOutline';
import EditIcon from '@mui/icons-material/Edit';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import Chip from '@mui/material/Chip';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogContentText from '@mui/material/DialogContentText';
import DialogTitle from '@mui/material/DialogTitle';
import Divider from '@mui/material/Divider';
import FormControlLabel from '@mui/material/FormControlLabel';
import IconButton from '@mui/material/IconButton';
import InputAdornment from '@mui/material/InputAdornment';
import List from '@mui/material/List';
import ListItem from '@mui/material/ListItem';
import ListItemText from '@mui/material/ListItemText';
import MenuItem from '@mui/material/MenuItem';
import Stack from '@mui/material/Stack';
import Switch from '@mui/material/Switch';
import TextField from '@mui/material/TextField';
import Tooltip from '@mui/material/Tooltip';
import Typography from '@mui/material/Typography';
import { Fragment, useState } from 'react';
import type { FormEvent } from 'react';

import { t, useT } from '@/i18n';
import StaffLayout from '@/layouts/StaffLayout';
import { parseRupees, perUnit, rupeesInput, unitLabels } from '@/lib/counter';
import type { Service, ServiceUnit, Shop } from '@/types';

interface Props {
    shop: Shop;
    services: Service[];
    units: ServiceUnit[];
}

interface Draft {
    name: string;
    unit: ServiceUnit;
    price_paisa: number;
    active: boolean;
    sort_order: number;
}

export default function Services({ shop, services, units }: Props) {
    useT();
    const [editing, setEditing] = useState<Service | 'new' | null>(null);
    const [deleting, setDeleting] = useState<Service | null>(null);
    const [price, setPrice] = useState('');
    const [priceError, setPriceError] = useState<string | null>(null);
    const form = useForm<Draft>({ name: '', unit: 'piece', price_paisa: 0, active: true, sort_order: 0 });

    const nextPosition = services.reduce((max, s) => Math.max(max, s.sort_order), 0) + 10;

    const open = (service: Service | 'new') => {
        form.clearErrors();
        setPriceError(null);
        if (service === 'new') {
            form.setData({ name: '', unit: 'piece', price_paisa: 0, active: true, sort_order: nextPosition });
            setPrice('');
        } else {
            form.setData({
                name: service.name,
                unit: service.unit,
                price_paisa: service.price_paisa,
                active: service.active,
                sort_order: service.sort_order,
            });
            setPrice(rupeesInput(service.price_paisa));
        }
        setEditing(service);
    };

    const save = (event: FormEvent) => {
        event.preventDefault();
        const paisa = parseRupees(price);
        if (paisa === null) {
            setPriceError(t('services.price_error'));
            return;
        }
        setPriceError(null);

        form.transform((data) => ({ ...data, price_paisa: paisa }));
        const options = { preserveScroll: true, onSuccess: () => setEditing(null) };
        if (editing === 'new') form.post('/staff/services', options);
        else if (editing) form.put(`/staff/services/${editing.id}`, options);
    };

    const toggle = (service: Service) => {
        router.put(
            `/staff/services/${service.id}`,
            {
                name: service.name,
                unit: service.unit,
                price_paisa: service.price_paisa,
                active: !service.active,
                sort_order: service.sort_order,
            },
            { preserveScroll: true },
        );
    };

    const remove = () => {
        if (deleting) router.delete(`/staff/services/${deleting.id}`, { preserveScroll: true });
        setDeleting(null);
    };

    return (
        <StaffLayout shopName={shop.name}>
            <Head title={t('order_show.services')} />

            <Stack
                direction={{ xs: 'column', sm: 'row' }}
                spacing={1.5}
                sx={{ mb: 2.5, justifyContent: 'space-between', alignItems: { xs: 'stretch', sm: 'flex-end' } }}
            >
                <Box>
                    <Typography variant="h5" component="h1">
                        {t('order_show.services')}
                    </Typography>
                    <Typography variant="body2" color="text.secondary">
                        {t('services.lead')}
                    </Typography>
                </Box>
                <Button variant="contained" startIcon={<AddIcon />} onClick={() => open('new')} sx={{ flexShrink: 0 }}>
                    {t('services.add')}
                </Button>
            </Stack>

            <Card>
                {services.length === 0 ? (
                    <Typography variant="body2" color="text.secondary" sx={{ p: 3, textAlign: 'center' }}>
                        {t('services.none')}
                    </Typography>
                ) : (
                    <List disablePadding>
                        {services.map((service, i) => (
                            <Fragment key={service.id}>
                                {i > 0 && <Divider component="li" />}
                                <ListItem
                                    sx={{ py: 1.25, gap: 1, opacity: service.active ? 1 : 0.6 }}
                                    secondaryAction={
                                        <Stack direction="row" spacing={0.5} sx={{ alignItems: 'center' }}>
                                            <Tooltip
                                                title={service.active ? t('services.offered') : t('services.off_tip')}
                                            >
                                                <Switch
                                                    checked={service.active}
                                                    onChange={() => toggle(service)}
                                                    slotProps={{
                                                        input: {
                                                            'aria-label': t('services.is_offered', {
                                                                name: service.name,
                                                            }),
                                                        },
                                                    }}
                                                />
                                            </Tooltip>
                                            <IconButton
                                                aria-label={t('common.edit_named', { name: service.name })}
                                                onClick={() => open(service)}
                                            >
                                                <EditIcon />
                                            </IconButton>
                                            <IconButton
                                                aria-label={t('common.delete_named', { name: service.name })}
                                                onClick={() => setDeleting(service)}
                                                sx={{ display: { xs: 'none', sm: 'inline-flex' } }}
                                            >
                                                <DeleteOutlineIcon />
                                            </IconButton>
                                        </Stack>
                                    }
                                >
                                    <ListItemText
                                        sx={{ pr: { xs: 12, sm: 18 } }}
                                        primary={
                                            <Stack direction="row" spacing={1} sx={{ alignItems: 'center' }}>
                                                <Typography variant="body1" sx={{ fontWeight: 600 }}>
                                                    {service.name}
                                                </Typography>
                                                {!service.active && <Chip size="small" label={t('services.off')} />}
                                            </Stack>
                                        }
                                        secondary={perUnit(service.price_paisa, service.unit)}
                                    />
                                </ListItem>
                            </Fragment>
                        ))}
                    </List>
                )}
            </Card>

            <Dialog
                open={editing !== null}
                onClose={() => setEditing(null)}
                aria-labelledby="service-title"
                fullWidth
                maxWidth="xs"
            >
                <Box component="form" onSubmit={save} noValidate>
                    <DialogTitle id="service-title">
                        {editing === 'new' ? t('services.add_title') : t('services.edit_title')}
                    </DialogTitle>
                    <DialogContent>
                        <Stack spacing={2} sx={{ pt: 1 }}>
                            <TextField
                                label={t('common.name')}
                                placeholder={t('services.name_hint')}
                                value={form.data.name}
                                onChange={(e) => form.setData('name', e.target.value)}
                                error={Boolean(form.errors.name)}
                                helperText={form.errors.name}
                                slotProps={{ htmlInput: { maxLength: 100 } }}
                                required
                                autoFocus
                            />
                            <Stack direction="row" spacing={1.5}>
                                <TextField
                                    label={t('services.price')}
                                    value={price}
                                    onChange={(e) => setPrice(e.target.value)}
                                    error={Boolean(priceError ?? form.errors.price_paisa)}
                                    helperText={priceError ?? form.errors.price_paisa}
                                    slotProps={{
                                        input: {
                                            startAdornment: (
                                                <InputAdornment position="start">{t('common.rs')}</InputAdornment>
                                            ),
                                        },
                                        htmlInput: { inputMode: 'decimal' },
                                    }}
                                    required
                                />
                                <TextField
                                    select
                                    label={t('services.per')}
                                    value={form.data.unit}
                                    onChange={(e) => form.setData('unit', e.target.value as ServiceUnit)}
                                    error={Boolean(form.errors.unit)}
                                    helperText={form.errors.unit}
                                    sx={{ maxWidth: 140 }}
                                >
                                    {units.map((unit) => (
                                        <MenuItem key={unit} value={unit}>
                                            {unitLabels[unit]}
                                        </MenuItem>
                                    ))}
                                </TextField>
                            </Stack>
                            <TextField
                                label={t('services.position')}
                                type="number"
                                value={form.data.sort_order}
                                onChange={(e) =>
                                    form.setData('sort_order', Math.max(0, Math.trunc(Number(e.target.value) || 0)))
                                }
                                error={Boolean(form.errors.sort_order)}
                                helperText={form.errors.sort_order ?? t('services.position_hint')}
                                slotProps={{ htmlInput: { min: 0, max: 100000, step: 10 } }}
                            />
                            <FormControlLabel
                                control={
                                    <Switch
                                        checked={form.data.active}
                                        onChange={(e) => form.setData('active', e.target.checked)}
                                    />
                                }
                                label={t('services.offered_counter')}
                            />
                        </Stack>
                    </DialogContent>
                    <DialogActions sx={{ px: 3, pb: 2, justifyContent: 'space-between' }}>
                        {editing !== 'new' && editing !== null ? (
                            <Button
                                color="error"
                                startIcon={<DeleteOutlineIcon />}
                                onClick={() => {
                                    setDeleting(editing);
                                    setEditing(null);
                                }}
                            >
                                {t('common.delete')}
                            </Button>
                        ) : (
                            <span />
                        )}
                        <Stack direction="row" spacing={1}>
                            <Button color="inherit" onClick={() => setEditing(null)}>
                                {t('common.cancel')}
                            </Button>
                            <Button type="submit" variant="contained" disabled={form.processing}>
                                {t('common.save')}
                            </Button>
                        </Stack>
                    </DialogActions>
                </Box>
            </Dialog>

            <Dialog open={deleting !== null} onClose={() => setDeleting(null)} fullWidth maxWidth="xs">
                <DialogTitle>{t('common.delete_confirm', { name: deleting?.name ?? '' })}</DialogTitle>
                <DialogContent>
                    <DialogContentText>{t('services.delete_body')}</DialogContentText>
                </DialogContent>
                <DialogActions sx={{ px: 3, pb: 2 }}>
                    <Button color="inherit" onClick={() => setDeleting(null)} autoFocus>
                        {t('common.keep_it')}
                    </Button>
                    <Button variant="contained" color="error" onClick={remove}>
                        {t('common.delete')}
                    </Button>
                </DialogActions>
            </Dialog>
        </StaffLayout>
    );
}
