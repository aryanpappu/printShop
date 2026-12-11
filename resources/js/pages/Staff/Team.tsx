import { Head, router, useForm, usePage } from '@inertiajs/react';
import DeleteOutlineIcon from '@mui/icons-material/DeleteOutline';
import KeyIcon from '@mui/icons-material/Key';
import PersonAddAlt1Icon from '@mui/icons-material/PersonAddAlt1';
import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import Chip from '@mui/material/Chip';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogContentText from '@mui/material/DialogContentText';
import DialogTitle from '@mui/material/DialogTitle';
import MenuItem from '@mui/material/MenuItem';
import Stack from '@mui/material/Stack';
import Table from '@mui/material/Table';
import TableBody from '@mui/material/TableBody';
import TableCell from '@mui/material/TableCell';
import TableContainer from '@mui/material/TableContainer';
import TableHead from '@mui/material/TableHead';
import TableRow from '@mui/material/TableRow';
import TextField from '@mui/material/TextField';
import Tooltip from '@mui/material/Tooltip';
import Typography from '@mui/material/Typography';
import { useState } from 'react';
import type { FormEvent } from 'react';

import { t, useT } from '@/i18n';
import type { TKey } from '@/i18n';
import StaffLayout from '@/layouts/StaffLayout';
import type { Shop } from '@/types';
import type { Account, Role } from '@/types/accounts';

interface Props {
    shop: Shop;
    members: Account[];
    me: number;
}

const roleLabels: Record<Role, TKey> = { owner: 'team.role.owner', staff: 'team.role.staff' };

export default function Team({ shop, members, me }: Props) {
    useT();
    const { errors } = usePage().props as { errors?: Record<string, string> };
    const [resetting, setResetting] = useState<Account | null>(null);
    const [removing, setRemoving] = useState<Account | null>(null);

    const addForm = useForm({ name: '', email: '', password: '', role: 'staff' as Role });
    const passwordForm = useForm({ password: '', password_confirmation: '' });

    const add = (event: FormEvent) => {
        event.preventDefault();
        addForm.post('/staff/team', { preserveScroll: true, onSuccess: () => addForm.reset() });
    };

    const changeRole = (member: Account, role: Role) => {
        router.patch(`/staff/team/${member.id}`, { role }, { preserveScroll: true });
    };

    const resetPassword = (event: FormEvent) => {
        event.preventDefault();
        if (!resetting) return;
        passwordForm.put(`/staff/team/${resetting.id}/password`, {
            preserveScroll: true,
            onSuccess: () => {
                passwordForm.reset();
                setResetting(null);
            },
        });
    };

    const remove = () => {
        if (removing) router.delete(`/staff/team/${removing.id}`, { preserveScroll: true });
        setRemoving(null);
    };

    const pageError = errors?.role ?? errors?.member;

    return (
        <StaffLayout shopName={shop.name}>
            <Head title={t('nav.team')} />

            <Box sx={{ mb: 2.5 }}>
                <Typography variant="h5" component="h1">
                    {t('nav.team')}
                </Typography>
                <Typography variant="body2" color="text.secondary">
                    {t('team.lead', { shop: shop.name })}
                </Typography>
            </Box>

            {pageError && (
                <Alert severity="error" sx={{ mb: 2 }}>
                    {pageError}
                </Alert>
            )}

            <Box
                sx={{
                    display: 'grid',
                    gap: 3,
                    gridTemplateColumns: { xs: 'minmax(0, 1fr)', lg: 'minmax(0, 1fr) 360px' },
                    alignItems: 'start',
                }}
            >
                <Card>
                    <TableContainer>
                        <Table size="small">
                            <TableHead>
                                <TableRow>
                                    <TableCell>{t('common.name')}</TableCell>
                                    <TableCell>{t('common.email')}</TableCell>
                                    <TableCell sx={{ width: 140 }}>{t('team.role')}</TableCell>
                                    <TableCell align="right">{t('team.actions')}</TableCell>
                                </TableRow>
                            </TableHead>
                            <TableBody>
                                {members.map((member) => {
                                    const isMe = member.id === me;
                                    return (
                                        <TableRow key={member.id} hover>
                                            <TableCell>
                                                <Stack direction="row" spacing={1} alignItems="center">
                                                    <Typography variant="body2" sx={{ fontWeight: 600 }}>
                                                        {member.name}
                                                    </Typography>
                                                    {isMe && (
                                                        <Chip label={t('team.you')} size="small" variant="outlined" />
                                                    )}
                                                </Stack>
                                            </TableCell>
                                            <TableCell sx={{ wordBreak: 'break-all' }}>{member.email}</TableCell>
                                            <TableCell>
                                                {isMe ? (
                                                    <Chip
                                                        label={t(roleLabels[member.role])}
                                                        size="small"
                                                        color="primary"
                                                    />
                                                ) : (
                                                    <TextField
                                                        select
                                                        value={member.role}
                                                        onChange={(e) => changeRole(member, e.target.value as Role)}
                                                        slotProps={{
                                                            htmlInput: {
                                                                'aria-label': t('team.role_of', { name: member.name }),
                                                            },
                                                        }}
                                                    >
                                                        <MenuItem value="staff">{t('team.role.staff')}</MenuItem>
                                                        <MenuItem value="owner">{t('team.role.owner')}</MenuItem>
                                                    </TextField>
                                                )}
                                            </TableCell>
                                            <TableCell align="right" sx={{ whiteSpace: 'nowrap' }}>
                                                {isMe ? (
                                                    <Typography variant="caption" color="text.secondary">
                                                        {t('team.own_details')}
                                                    </Typography>
                                                ) : (
                                                    <>
                                                        <Tooltip title={t('team.set_password')}>
                                                            <Button
                                                                size="small"
                                                                color="inherit"
                                                                startIcon={<KeyIcon />}
                                                                onClick={() => {
                                                                    passwordForm.reset();
                                                                    passwordForm.clearErrors();
                                                                    setResetting(member);
                                                                }}
                                                            >
                                                                {t('common.password')}
                                                            </Button>
                                                        </Tooltip>
                                                        <Button
                                                            size="small"
                                                            color="error"
                                                            startIcon={<DeleteOutlineIcon />}
                                                            onClick={() => setRemoving(member)}
                                                        >
                                                            {t('common.remove')}
                                                        </Button>
                                                    </>
                                                )}
                                            </TableCell>
                                        </TableRow>
                                    );
                                })}
                            </TableBody>
                        </Table>
                    </TableContainer>
                </Card>

                <Card>
                    <CardContent>
                        <Stack component="form" onSubmit={add} spacing={2}>
                            <Box>
                                <Typography variant="h6" component="h2">
                                    {t('team.add_title')}
                                </Typography>
                                <Typography variant="body2" color="text.secondary">
                                    {t('team.add_hint')}
                                </Typography>
                            </Box>
                            <TextField
                                label={t('common.name')}
                                value={addForm.data.name}
                                onChange={(e) => addForm.setData('name', e.target.value)}
                                error={Boolean(addForm.errors.name)}
                                helperText={addForm.errors.name}
                                required
                            />
                            <TextField
                                label={t('common.email')}
                                type="email"
                                autoComplete="off"
                                value={addForm.data.email}
                                onChange={(e) => addForm.setData('email', e.target.value)}
                                error={Boolean(addForm.errors.email)}
                                helperText={addForm.errors.email}
                                required
                            />
                            <TextField
                                label={t('team.start_password')}
                                type="password"
                                autoComplete="new-password"
                                value={addForm.data.password}
                                onChange={(e) => addForm.setData('password', e.target.value)}
                                error={Boolean(addForm.errors.password)}
                                helperText={addForm.errors.password ?? t('signup.password_help')}
                                required
                            />
                            <TextField
                                select
                                label={t('team.role')}
                                value={addForm.data.role}
                                onChange={(e) => addForm.setData('role', e.target.value as Role)}
                                error={Boolean(addForm.errors.role)}
                                helperText={addForm.errors.role}
                            >
                                <MenuItem value="staff">{t('team.staff_desc')}</MenuItem>
                                <MenuItem value="owner">{t('team.owner_desc')}</MenuItem>
                            </TextField>
                            <Button
                                type="submit"
                                variant="contained"
                                startIcon={<PersonAddAlt1Icon />}
                                disabled={addForm.processing}
                            >
                                {t('team.add')}
                            </Button>
                        </Stack>
                    </CardContent>
                </Card>
            </Box>

            <Dialog open={resetting !== null} onClose={() => setResetting(null)} fullWidth maxWidth="xs">
                <Box component="form" onSubmit={resetPassword}>
                    <DialogTitle>{t('team.set_password')}</DialogTitle>
                    <DialogContent>
                        <DialogContentText sx={{ mb: 2 }}>
                            {t('team.reset_body', { name: resetting?.name ?? '' })}
                        </DialogContentText>
                        <Stack spacing={2}>
                            <TextField
                                label={t('team.new_password')}
                                type="password"
                                autoComplete="new-password"
                                value={passwordForm.data.password}
                                onChange={(e) => passwordForm.setData('password', e.target.value)}
                                error={Boolean(passwordForm.errors.password)}
                                helperText={passwordForm.errors.password ?? t('signup.password_help')}
                                required
                                autoFocus
                            />
                            <TextField
                                label={t('team.repeat_password')}
                                type="password"
                                autoComplete="new-password"
                                value={passwordForm.data.password_confirmation}
                                onChange={(e) => passwordForm.setData('password_confirmation', e.target.value)}
                                required
                            />
                        </Stack>
                    </DialogContent>
                    <DialogActions>
                        <Button onClick={() => setResetting(null)}>{t('common.cancel')}</Button>
                        <Button type="submit" variant="contained" disabled={passwordForm.processing}>
                            {t('team.save_password')}
                        </Button>
                    </DialogActions>
                </Box>
            </Dialog>

            <Dialog open={removing !== null} onClose={() => setRemoving(null)}>
                <DialogTitle>{t('team.remove_title', { name: removing?.name ?? '' })}</DialogTitle>
                <DialogContent>
                    <DialogContentText>{t('team.remove_body')}</DialogContentText>
                </DialogContent>
                <DialogActions>
                    <Button onClick={() => setRemoving(null)}>{t('common.keep')}</Button>
                    <Button color="error" variant="contained" onClick={remove}>
                        {t('common.remove')}
                    </Button>
                </DialogActions>
            </Dialog>
        </StaffLayout>
    );
}
