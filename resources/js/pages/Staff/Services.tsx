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
            setPriceError('Enter the price in rupees, such as 30 or 12.50.');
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
            <Head title="Services" />

            <Stack
                direction={{ xs: 'column', sm: 'row' }}
                spacing={1.5}
                sx={{ mb: 2.5, justifyContent: 'space-between', alignItems: { xs: 'stretch', sm: 'flex-end' } }}
            >
                <Box>
                    <Typography variant="h5" component="h1">
                        Services
                    </Typography>
                    <Typography variant="body2" color="text.secondary">
                        Jobs you do besides printing a customer's file, such as photocopies, lamination or form filling.
                        Staff pick them when they take a counter order.
                    </Typography>
                </Box>
                <Button variant="contained" startIcon={<AddIcon />} onClick={() => open('new')} sx={{ flexShrink: 0 }}>
                    Add service
                </Button>
            </Stack>

            <Card>
                {services.length === 0 ? (
                    <Typography variant="body2" color="text.secondary" sx={{ p: 3, textAlign: 'center' }}>
                        No services yet. Add the jobs you charge for at the counter.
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
                                            <Tooltip title={service.active ? 'Offered' : 'Switched off'}>
                                                <Switch
                                                    checked={service.active}
                                                    onChange={() => toggle(service)}
                                                    slotProps={{
                                                        input: {
                                                            'aria-label': `${service.name} is offered`,
                                                        },
                                                    }}
                                                />
                                            </Tooltip>
                                            <IconButton
                                                aria-label={`Edit ${service.name}`}
                                                onClick={() => open(service)}
                                            >
                                                <EditIcon />
                                            </IconButton>
                                            <IconButton
                                                aria-label={`Delete ${service.name}`}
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
                                                {!service.active && <Chip size="small" label="Off" />}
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
                    <DialogTitle id="service-title">{editing === 'new' ? 'Add a service' : 'Edit service'}</DialogTitle>
                    <DialogContent>
                        <Stack spacing={2} sx={{ pt: 1 }}>
                            <TextField
                                label="Name"
                                placeholder="Lamination A4"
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
                                    label="Price"
                                    value={price}
                                    onChange={(e) => setPrice(e.target.value)}
                                    error={Boolean(priceError ?? form.errors.price_paisa)}
                                    helperText={priceError ?? form.errors.price_paisa}
                                    slotProps={{
                                        input: { startAdornment: <InputAdornment position="start">Rs</InputAdornment> },
                                        htmlInput: { inputMode: 'decimal' },
                                    }}
                                    required
                                />
                                <TextField
                                    select
                                    label="Per"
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
                                label="Position in the list"
                                type="number"
                                value={form.data.sort_order}
                                onChange={(e) =>
                                    form.setData('sort_order', Math.max(0, Math.trunc(Number(e.target.value) || 0)))
                                }
                                error={Boolean(form.errors.sort_order)}
                                helperText={form.errors.sort_order ?? 'Lower numbers come first on the counter form.'}
                                slotProps={{ htmlInput: { min: 0, max: 100000, step: 10 } }}
                            />
                            <FormControlLabel
                                control={
                                    <Switch
                                        checked={form.data.active}
                                        onChange={(e) => form.setData('active', e.target.checked)}
                                    />
                                }
                                label="Offered at the counter"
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
                                Delete
                            </Button>
                        ) : (
                            <span />
                        )}
                        <Stack direction="row" spacing={1}>
                            <Button color="inherit" onClick={() => setEditing(null)}>
                                Cancel
                            </Button>
                            <Button type="submit" variant="contained" disabled={form.processing}>
                                Save
                            </Button>
                        </Stack>
                    </DialogActions>
                </Box>
            </Dialog>

            <Dialog open={deleting !== null} onClose={() => setDeleting(null)} fullWidth maxWidth="xs">
                <DialogTitle>Delete {deleting?.name}?</DialogTitle>
                <DialogContent>
                    <DialogContentText>
                        It won't be offered on new counter orders. Orders that already have it keep its name and price.
                        To stop offering it for a while, switch it off instead.
                    </DialogContentText>
                </DialogContent>
                <DialogActions sx={{ px: 3, pb: 2 }}>
                    <Button color="inherit" onClick={() => setDeleting(null)} autoFocus>
                        Keep it
                    </Button>
                    <Button variant="contained" color="error" onClick={remove}>
                        Delete
                    </Button>
                </DialogActions>
            </Dialog>
        </StaffLayout>
    );
}
