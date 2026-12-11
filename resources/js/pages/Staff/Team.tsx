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

import StaffLayout from '@/layouts/StaffLayout';
import type { Shop } from '@/types';
import type { Account, Role } from '@/types/accounts';

interface Props {
    shop: Shop;
    members: Account[];
    me: number;
}

const roleLabels: Record<Role, string> = { owner: 'Owner', staff: 'Staff' };

export default function Team({ shop, members, me }: Props) {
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
            <Head title="Team" />

            <Box sx={{ mb: 2.5 }}>
                <Typography variant="h5" component="h1">
                    Team
                </Typography>
                <Typography variant="body2" color="text.secondary">
                    Choose who can log in to {shop.name}. Owners can also change prices and manage the team.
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
                                    <TableCell>Name</TableCell>
                                    <TableCell>Email</TableCell>
                                    <TableCell sx={{ width: 140 }}>Role</TableCell>
                                    <TableCell align="right">Actions</TableCell>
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
                                                    {isMe && <Chip label="You" size="small" variant="outlined" />}
                                                </Stack>
                                            </TableCell>
                                            <TableCell sx={{ wordBreak: 'break-all' }}>{member.email}</TableCell>
                                            <TableCell>
                                                {isMe ? (
                                                    <Chip
                                                        label={roleLabels[member.role]}
                                                        size="small"
                                                        color="primary"
                                                    />
                                                ) : (
                                                    <TextField
                                                        select
                                                        value={member.role}
                                                        onChange={(e) => changeRole(member, e.target.value as Role)}
                                                        slotProps={{
                                                            htmlInput: { 'aria-label': `Role of ${member.name}` },
                                                        }}
                                                    >
                                                        <MenuItem value="staff">Staff</MenuItem>
                                                        <MenuItem value="owner">Owner</MenuItem>
                                                    </TextField>
                                                )}
                                            </TableCell>
                                            <TableCell align="right" sx={{ whiteSpace: 'nowrap' }}>
                                                {isMe ? (
                                                    <Typography variant="caption" color="text.secondary">
                                                        Change your own details on the Account page
                                                    </Typography>
                                                ) : (
                                                    <>
                                                        <Tooltip title="Set a new password">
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
                                                                Password
                                                            </Button>
                                                        </Tooltip>
                                                        <Button
                                                            size="small"
                                                            color="error"
                                                            startIcon={<DeleteOutlineIcon />}
                                                            onClick={() => setRemoving(member)}
                                                        >
                                                            Remove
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
                                    Add a team member
                                </Typography>
                                <Typography variant="body2" color="text.secondary">
                                    Give them this password. They can change it from their Account page.
                                </Typography>
                            </Box>
                            <TextField
                                label="Name"
                                value={addForm.data.name}
                                onChange={(e) => addForm.setData('name', e.target.value)}
                                error={Boolean(addForm.errors.name)}
                                helperText={addForm.errors.name}
                                required
                            />
                            <TextField
                                label="Email"
                                type="email"
                                autoComplete="off"
                                value={addForm.data.email}
                                onChange={(e) => addForm.setData('email', e.target.value)}
                                error={Boolean(addForm.errors.email)}
                                helperText={addForm.errors.email}
                                required
                            />
                            <TextField
                                label="Starting password"
                                type="password"
                                autoComplete="new-password"
                                value={addForm.data.password}
                                onChange={(e) => addForm.setData('password', e.target.value)}
                                error={Boolean(addForm.errors.password)}
                                helperText={addForm.errors.password ?? 'At least 8 characters.'}
                                required
                            />
                            <TextField
                                select
                                label="Role"
                                value={addForm.data.role}
                                onChange={(e) => addForm.setData('role', e.target.value as Role)}
                                error={Boolean(addForm.errors.role)}
                                helperText={addForm.errors.role}
                            >
                                <MenuItem value="staff">Staff: works the print queue</MenuItem>
                                <MenuItem value="owner">Owner: also prices and team</MenuItem>
                            </TextField>
                            <Button
                                type="submit"
                                variant="contained"
                                startIcon={<PersonAddAlt1Icon />}
                                disabled={addForm.processing}
                            >
                                Add to team
                            </Button>
                        </Stack>
                    </CardContent>
                </Card>
            </Box>

            <Dialog open={resetting !== null} onClose={() => setResetting(null)} fullWidth maxWidth="xs">
                <Box component="form" onSubmit={resetPassword}>
                    <DialogTitle>Set a new password</DialogTitle>
                    <DialogContent>
                        <DialogContentText sx={{ mb: 2 }}>
                            {resetting?.name} will be logged out on their other devices and will need this password to
                            log in again.
                        </DialogContentText>
                        <Stack spacing={2}>
                            <TextField
                                label="New password"
                                type="password"
                                autoComplete="new-password"
                                value={passwordForm.data.password}
                                onChange={(e) => passwordForm.setData('password', e.target.value)}
                                error={Boolean(passwordForm.errors.password)}
                                helperText={passwordForm.errors.password ?? 'At least 8 characters.'}
                                required
                                autoFocus
                            />
                            <TextField
                                label="Repeat new password"
                                type="password"
                                autoComplete="new-password"
                                value={passwordForm.data.password_confirmation}
                                onChange={(e) => passwordForm.setData('password_confirmation', e.target.value)}
                                required
                            />
                        </Stack>
                    </DialogContent>
                    <DialogActions>
                        <Button onClick={() => setResetting(null)}>Cancel</Button>
                        <Button type="submit" variant="contained" disabled={passwordForm.processing}>
                            Save password
                        </Button>
                    </DialogActions>
                </Box>
            </Dialog>

            <Dialog open={removing !== null} onClose={() => setRemoving(null)}>
                <DialogTitle>Remove {removing?.name}?</DialogTitle>
                <DialogContent>
                    <DialogContentText>
                        Their account is deleted and they can no longer log in. Orders stay in the shop&apos;s history.
                    </DialogContentText>
                </DialogContent>
                <DialogActions>
                    <Button onClick={() => setRemoving(null)}>Keep</Button>
                    <Button color="error" variant="contained" onClick={remove}>
                        Remove
                    </Button>
                </DialogActions>
            </Dialog>
        </StaffLayout>
    );
}
