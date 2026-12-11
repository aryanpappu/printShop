import { Head, Link } from '@inertiajs/react';
import type { InertiaLinkProps } from '@inertiajs/react';
import ChevronRightIcon from '@mui/icons-material/ChevronRight';
import PhoneIphoneIcon from '@mui/icons-material/PhoneIphone';
import PrintIcon from '@mui/icons-material/Print';
import QrCode2Icon from '@mui/icons-material/QrCode2';
import StorefrontIcon from '@mui/icons-material/Storefront';
import Box from '@mui/material/Box';
import Card from '@mui/material/Card';
import CardActionArea from '@mui/material/CardActionArea';
import MuiLink from '@mui/material/Link';
import Stack from '@mui/material/Stack';
import Typography from '@mui/material/Typography';
import type { AnchorHTMLAttributes, Ref } from 'react';

import { useT } from '@/i18n';
import type { TKey } from '@/i18n';
import PublicLayout from '@/layouts/PublicLayout';

const howItWorks: { icon: typeof QrCode2Icon; label: TKey }[] = [
    { icon: QrCode2Icon, label: 'home.step_scan' },
    { icon: PhoneIphoneIcon, label: 'home.step_upload' },
    { icon: PrintIcon, label: 'home.step_collect' },
];

interface ListedShop {
    slug: string;
    name: string;
    address: string;
}

export default function Home({ shops, directory }: { shops: ListedShop[]; directory: boolean }) {
    const { t, digits } = useT();

    return (
        <PublicLayout>
            <Head title={t('home.title')} />
            <Box
                component="section"
                sx={{
                    position: 'relative',
                    overflow: 'hidden',
                    borderRadius: 6,
                    px: { xs: 3, sm: 4 },
                    py: { xs: 4, sm: 5 },
                    color: 'common.white',
                    background: (theme) =>
                        `linear-gradient(135deg, ${theme.palette.primary.dark} 0%, ${theme.palette.primary.main} 100%)`,
                }}
            >
                <Box
                    aria-hidden
                    sx={{
                        position: 'absolute',
                        top: -60,
                        right: -60,
                        width: 180,
                        height: 180,
                        borderRadius: '50%',
                        bgcolor: 'secondary.light',
                        opacity: 0.18,
                    }}
                />
                <Typography
                    variant="overline"
                    sx={{ color: 'secondary.light', fontWeight: 600, letterSpacing: 1.2, lineHeight: 1.5 }}
                >
                    {t('home.kicker')}
                </Typography>
                <Typography
                    component="h1"
                    variant="h4"
                    sx={{ mt: 1, fontSize: { xs: 28, sm: 32 }, lineHeight: 1.2, position: 'relative' }}
                >
                    {t('home.headline')}
                </Typography>
                <Typography sx={{ mt: 1.5, opacity: 0.85, position: 'relative' }}>{t('home.intro')}</Typography>
                <Stack direction="row" spacing={1} sx={{ mt: 3, position: 'relative' }}>
                    {howItWorks.map(({ icon: Icon, label }, i) => (
                        <Box
                            key={label}
                            sx={{
                                flex: 1,
                                minWidth: 0,
                                borderRadius: 3,
                                bgcolor: 'rgba(255, 255, 255, 0.1)',
                                px: 1,
                                py: 1.25,
                                textAlign: 'center',
                            }}
                        >
                            <Icon sx={{ color: 'secondary.light' }} />
                            <Typography variant="caption" component="p" sx={{ lineHeight: 1.3 }}>
                                {digits(String(i + 1))}. {t(label)}
                            </Typography>
                        </Box>
                    ))}
                </Stack>
            </Box>

            {directory ? (
                <>
                    <Typography component="h2" variant="h6" sx={{ mt: 4, mb: 1.5, fontSize: 18 }}>
                        {t('home.shops')}
                    </Typography>
                    {shops.length === 0 ? (
                        <Typography variant="body2" color="text.secondary">
                            {t('home.no_shops')}
                        </Typography>
                    ) : (
                        <Stack component="ul" spacing={1.5} sx={{ listStyle: 'none', m: 0, p: 0 }}>
                            {shops.map((shop) => (
                                <li key={shop.slug}>
                                    <Card
                                        sx={{
                                            borderRadius: 4,
                                            transition: 'border-color .15s',
                                            '&:hover': { borderColor: 'primary.main' },
                                        }}
                                    >
                                        <CardActionArea
                                            component={RouterLink}
                                            href={`/s/${shop.slug}`}
                                            sx={{ display: 'flex', alignItems: 'center', gap: 2, px: 2.5, py: 2 }}
                                        >
                                            <Box
                                                sx={{
                                                    display: 'grid',
                                                    placeItems: 'center',
                                                    width: 44,
                                                    height: 44,
                                                    flexShrink: 0,
                                                    borderRadius: 3,
                                                    bgcolor: 'rgba(23, 89, 93, 0.08)',
                                                    color: 'primary.main',
                                                }}
                                            >
                                                <StorefrontIcon />
                                            </Box>
                                            <Box sx={{ flex: 1, minWidth: 0 }}>
                                                <Typography fontWeight={600} noWrap>
                                                    {shop.name}
                                                </Typography>
                                                {shop.address && (
                                                    <Typography variant="body2" color="text.secondary" noWrap>
                                                        {shop.address}
                                                    </Typography>
                                                )}
                                            </Box>
                                            <Stack
                                                direction="row"
                                                alignItems="center"
                                                sx={{ color: 'primary.main', flexShrink: 0 }}
                                            >
                                                <Typography variant="body2" fontWeight={600}>
                                                    {t('home.order')}
                                                </Typography>
                                                <ChevronRightIcon fontSize="small" />
                                            </Stack>
                                        </CardActionArea>
                                    </Card>
                                </li>
                            ))}
                        </Stack>
                    )}
                </>
            ) : (
                <Typography variant="body2" color="text.secondary" align="center" sx={{ mt: 4 }}>
                    {t('home.scan_to_start')}
                </Typography>
            )}

            <Typography variant="body2" color="text.secondary" align="center" sx={{ mt: 5 }}>
                {t('home.run_a_shop')}{' '}
                <MuiLink component={RouterLink} href="/login" fontWeight={600}>
                    {t('home.staff_login')}
                </MuiLink>
            </Typography>
        </PublicLayout>
    );
}

// Lets MUI components render an Inertia <Link> (client-side visit) through their `component` prop.
function RouterLink(props: AnchorHTMLAttributes<HTMLAnchorElement> & { href: string; ref?: Ref<HTMLAnchorElement> }) {
    return <Link {...(props as InertiaLinkProps)} />;
}
