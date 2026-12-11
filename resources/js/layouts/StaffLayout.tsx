import { router, usePage } from '@inertiajs/react';
import AccountCircleIcon from '@mui/icons-material/AccountCircle';
import AddCircleIcon from '@mui/icons-material/AddCircle';
import BarChartIcon from '@mui/icons-material/BarChart';
import DesignServicesIcon from '@mui/icons-material/DesignServices';
import GroupIcon from '@mui/icons-material/Group';
import HistoryIcon from '@mui/icons-material/History';
import ListAltIcon from '@mui/icons-material/ListAlt';
import LocalPrintshopIcon from '@mui/icons-material/LocalPrintshop';
import LogoutIcon from '@mui/icons-material/Logout';
import MenuIcon from '@mui/icons-material/Menu';
import MenuBookIcon from '@mui/icons-material/MenuBook';
import QrCode2Icon from '@mui/icons-material/QrCode2';
import ReceiptLongIcon from '@mui/icons-material/ReceiptLong';
import StorefrontIcon from '@mui/icons-material/Storefront';
import Alert from '@mui/material/Alert';
import AppBar from '@mui/material/AppBar';
import BottomNavigation from '@mui/material/BottomNavigation';
import BottomNavigationAction from '@mui/material/BottomNavigationAction';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Container from '@mui/material/Container';
import Drawer from '@mui/material/Drawer';
import List from '@mui/material/List';
import ListItemButton from '@mui/material/ListItemButton';
import ListItemIcon from '@mui/material/ListItemIcon';
import ListItemText from '@mui/material/ListItemText';
import Paper from '@mui/material/Paper';
import Snackbar from '@mui/material/Snackbar';
import Toolbar from '@mui/material/Toolbar';
import Typography from '@mui/material/Typography';
import { useEffect, useState } from 'react';
import type { ReactNode } from 'react';

import LanguageMenu, { LanguageToggle } from '@/components/LanguageMenu';
import Logo from '@/components/Logo';
import { t, useT } from '@/i18n';
import { useServiceWorker } from '@/lib/serviceWorker';

interface SharedProps {
    auth: { name: string; role: string; super_admin?: boolean; has_shop?: boolean } | null;
    [key: string]: unknown;
}

interface NavItem {
    href: string;
    label: string;
    short?: string;
    icon: ReactNode;
}

/** The height of the bottom navigation bar on phones and small tablets. */
const BOTTOM_NAV = 64;

function visit(href: string) {
    router.visit(href);
}

/**
 * Which pages a user can reach. Staff and owners work a shop's queue; only
 * owners change its services, prices, team and reports; platform admins
 * also see the shop directory, and may have no shop of their own.
 */
function navItems(auth: SharedProps['auth']) {
    const hasShop = auth?.has_shop !== false;
    const owner = auth?.role === 'owner' && hasShop;

    const main: NavItem[] = hasShop
        ? [
              { href: '/staff', label: t('nav.queue'), short: t('nav.queue_short'), icon: <LocalPrintshopIcon /> },
              { href: '/staff/orders', label: t('nav.orders'), icon: <ListAltIcon /> },
          ]
        : [];
    const counter: NavItem | null = hasShop
        ? { href: '/staff/orders/new', label: t('nav.counter'), short: t('nav.counter_short'), icon: <AddCircleIcon /> }
        : null;
    const more: NavItem[] = [
        ...(owner
            ? [
                  { href: '/staff/services', label: t('nav.services'), icon: <DesignServicesIcon /> },
                  { href: '/staff/settings', label: t('nav.settings'), icon: <QrCode2Icon /> },
                  { href: '/staff/team', label: t('nav.team'), icon: <GroupIcon /> },
                  { href: '/staff/reports', label: t('nav.reports'), icon: <BarChartIcon /> },
                  { href: '/staff/expenses', label: t('nav.expenses'), icon: <ReceiptLongIcon /> },
                  { href: '/staff/activity', label: t('nav.activity'), icon: <HistoryIcon /> },
              ]
            : []),
        ...(hasShop ? [{ href: '/staff/accounts', label: t('nav.accounts'), icon: <MenuBookIcon /> }] : []),
        ...(auth?.super_admin === true ? [{ href: '/admin', label: t('nav.shops'), icon: <StorefrontIcon /> }] : []),
        ...(auth?.super_admin === true && !owner
            ? [{ href: '/admin/activity', label: t('nav.activity'), icon: <HistoryIcon /> }]
            : []),
        { href: '/staff/account', label: t('nav.account'), icon: <AccountCircleIcon /> },
    ];

    return { main, counter, more };
}

function isActive(url: string, href: string) {
    const path = url.split('?')[0];
    if (href === '/staff') return path === '/staff' || path === '/staff/';
    if (href === '/staff/orders') return path === href || (path.startsWith(href + '/') && path !== '/staff/orders/new');
    return path === href || path.startsWith(href + '/');
}

export default function StaffLayout({ children, shopName }: { children: ReactNode; shopName: string }) {
    const { props, flash, url } = usePage<SharedProps>();
    useT();
    const toast = typeof flash?.toast === 'string' ? flash.toast : null;
    const [open, setOpen] = useState(false);
    const [moreOpen, setMoreOpen] = useState(false);

    useEffect(() => setOpen(toast !== null), [toast, flash]);
    useServiceWorker(true);

    const { main, counter, more } = navItems(props.auth);

    const tab = (item: NavItem) => {
        const active = url === item.href || url.startsWith(item.href + '?');
        return (
            <Button
                key={item.href}
                href={item.href}
                onClick={(event) => {
                    event.preventDefault();
                    visit(item.href);
                }}
                variant={active ? 'contained' : 'text'}
                color={active ? 'primary' : 'inherit'}
                size="small"
            >
                {item.label}
            </Button>
        );
    };

    // On phones the bar holds the everyday pages and "More" opens the rest.
    // A platform admin with no shop has no queue, so their own pages go in
    // the bar instead.
    const everyday = [...main, ...(counter ? [counter] : [])];
    const bottom = everyday.length > 0 ? everyday : more.slice(0, 3);
    const drawer = everyday.length > 0 ? more : more.slice(3);
    const moreActive = drawer.some((item) => isActive(url, item.href));
    const current = moreActive ? 'more' : (bottom.find((item) => isActive(url, item.href))?.href ?? false);

    return (
        <Box sx={{ minHeight: '100vh', bgcolor: 'background.default' }}>
            <AppBar
                className="no-print"
                position="sticky"
                color="inherit"
                elevation={0}
                sx={{ borderBottom: 1, borderColor: 'divider' }}
            >
                <Container maxWidth="xl">
                    <Toolbar disableGutters sx={{ gap: 2, flexWrap: 'wrap', py: 1 }}>
                        <Logo />
                        <Typography variant="body2" color="text.secondary" noWrap sx={{ minWidth: 0, flexShrink: 1 }}>
                            {shopName}
                        </Typography>
                        <Box
                            component="nav"
                            aria-label={t('nav.staff_pages')}
                            sx={{
                                ml: 'auto',
                                display: { xs: 'none', md: 'flex' },
                                flexWrap: 'wrap',
                                gap: 1,
                                alignItems: 'center',
                            }}
                        >
                            {main.map(tab)}
                            {more.map(tab)}
                            <Button
                                size="small"
                                color="inherit"
                                startIcon={<LogoutIcon />}
                                onClick={() => router.post('/staff/logout')}
                            >
                                {t('nav.logout')}
                            </Button>
                            <LanguageMenu />
                        </Box>
                        <Box sx={{ ml: 'auto', display: { xs: 'flex', md: 'none' } }}>
                            <LanguageMenu />
                        </Box>
                    </Toolbar>
                </Container>
            </AppBar>

            <Container
                maxWidth="xl"
                sx={{ py: 3, pb: { xs: `calc(${BOTTOM_NAV}px + 24px + env(safe-area-inset-bottom))`, md: 3 } }}
            >
                <ShopStatusNotice status={props.shop_status} />
                {children}
            </Container>

            <Paper
                className="no-print"
                component="nav"
                aria-label={t('nav.staff_pages')}
                elevation={8}
                sx={{
                    display: { xs: 'block', md: 'none' },
                    position: 'fixed',
                    left: 0,
                    right: 0,
                    bottom: 0,
                    zIndex: (theme) => theme.zIndex.appBar,
                    borderRadius: 0,
                    pb: 'env(safe-area-inset-bottom)',
                }}
            >
                <BottomNavigation
                    showLabels
                    value={current}
                    onChange={(_, value: string) => {
                        if (value === 'more') setMoreOpen(true);
                        else visit(value);
                    }}
                    sx={{ height: BOTTOM_NAV }}
                >
                    {bottom.map((item) => (
                        <BottomNavigationAction
                            key={item.href}
                            value={item.href}
                            label={item.short ?? item.label}
                            icon={item.icon}
                            href={item.href}
                            onClick={(event) => event.preventDefault()}
                            sx={{ minWidth: 0 }}
                        />
                    ))}
                    <BottomNavigationAction
                        value="more"
                        label={t('nav.more')}
                        icon={<MenuIcon />}
                        sx={{ minWidth: 0 }}
                    />
                </BottomNavigation>
            </Paper>

            <Drawer
                anchor="bottom"
                open={moreOpen}
                onClose={() => setMoreOpen(false)}
                slotProps={{ paper: { sx: { borderTopLeftRadius: 16, borderTopRightRadius: 16, pb: 2 } } }}
            >
                <List aria-label={t('nav.more_pages')}>
                    {drawer.map((item) => (
                        <ListItemButton
                            key={item.href}
                            selected={isActive(url, item.href)}
                            onClick={() => {
                                setMoreOpen(false);
                                visit(item.href);
                            }}
                            sx={{ minHeight: 52 }}
                        >
                            <ListItemIcon>{item.icon}</ListItemIcon>
                            <ListItemText primary={item.label} />
                        </ListItemButton>
                    ))}
                    <ListItemButton
                        onClick={() => {
                            setMoreOpen(false);
                            router.post('/staff/logout');
                        }}
                        sx={{ minHeight: 52 }}
                    >
                        <ListItemIcon>
                            <LogoutIcon />
                        </ListItemIcon>
                        <ListItemText primary={t('nav.logout')} />
                    </ListItemButton>
                </List>
                <Box sx={{ px: 2, pt: 1 }}>
                    <LanguageToggle />
                </Box>
            </Drawer>

            <Snackbar
                open={open}
                autoHideDuration={3000}
                onClose={() => setOpen(false)}
                anchorOrigin={{ vertical: 'bottom', horizontal: 'center' }}
                sx={{ bottom: { xs: BOTTOM_NAV + 16, md: 24 } }}
            >
                <Alert severity="success" variant="filled" onClose={() => setOpen(false)}>
                    {toast}
                </Alert>
            </Snackbar>
        </Box>
    );
}

/**
 * A shop that signed itself up waits for a platform admin before customers
 * can order; a suspended shop takes no orders. Staff see why.
 */
function ShopStatusNotice({ status }: { status: unknown }) {
    if (status === 'pending') {
        return (
            <Alert severity="info" className="no-print" sx={{ mb: 2 }}>
                {t('shop_status.pending')}
            </Alert>
        );
    }
    if (status === 'suspended') {
        return (
            <Alert severity="warning" className="no-print" sx={{ mb: 2 }}>
                {t('shop_status.suspended')}
            </Alert>
        );
    }
    return null;
}
