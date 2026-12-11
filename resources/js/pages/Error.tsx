import { Head, Link } from '@inertiajs/react';
import type { InertiaLinkProps } from '@inertiajs/react';
import HomeOutlinedIcon from '@mui/icons-material/HomeOutlined';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import Typography from '@mui/material/Typography';
import type { AnchorHTMLAttributes, Ref } from 'react';

import { t, useT } from '@/i18n';
import type { TKey } from '@/i18n';
import PublicLayout from '@/layouts/PublicLayout';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

const titles: Record<number, TKey> = {
    403: 'error.title.403',
    404: 'error.title.404',
    410: 'error.title.410',
    419: 'error.title.419',
    429: 'error.title.429',
    500: 'error.title.500',
    503: 'error.title.503',
};

const explanations: Record<number, TKey> = {
    403: 'error.explain.403',
    404: 'error.explain.404',
    410: 'error.explain.410',
    419: 'error.explain.419',
    429: 'error.explain.429',
    500: 'error.explain.500',
    503: 'error.explain.503',
};

// The plain status texts the framework sends when a handler gave no message
// of its own; a handler's own message, such as why a file is gone, is shown.
const generic =
    /^(not found|forbidden|unauthorized|gone|page expired|too many requests|service unavailable|(internal )?server error|bad request|method not allowed)\.?$/i;

export default function Error({ error }: Props) {
    useT();
    const title = t(titles[error.status] ?? 'error.title.500');
    const own = error.status < 500 && error.message && !generic.test(error.message.trim()) ? error.message : undefined;
    const explain = explanations[error.status] ?? (error.status >= 500 ? explanations[500] : undefined);
    const explanation = own ?? (explain ? t(explain) : undefined);

    return (
        <PublicLayout>
            <Head title={title} />
            <Card component="main" sx={{ borderRadius: 6, textAlign: 'center' }}>
                <CardContent sx={{ px: { xs: 3, sm: 5 }, py: 5 }}>
                    <Typography
                        sx={{
                            fontFamily: 'ui-monospace, SFMono-Regular, Menlo, monospace',
                            fontSize: 56,
                            fontWeight: 700,
                            lineHeight: 1,
                            color: 'primary.main',
                            opacity: 0.85,
                        }}
                    >
                        {error.status}
                    </Typography>
                    <Typography component="h1" variant="h5" sx={{ mt: 2 }}>
                        {title}
                    </Typography>
                    {explanation && (
                        <Typography color="text.secondary" sx={{ mt: 1 }}>
                            {explanation}
                        </Typography>
                    )}
                    <Box sx={{ mt: 3 }}>
                        <Button
                            component={RouterLink}
                            href="/"
                            variant="contained"
                            startIcon={<HomeOutlinedIcon />}
                            sx={{ borderRadius: 3 }}
                        >
                            {t('error.home')}
                        </Button>
                    </Box>
                </CardContent>
            </Card>
        </PublicLayout>
    );
}

// Lets MUI components render an Inertia <Link> (client-side visit) through their `component` prop.
function RouterLink(props: AnchorHTMLAttributes<HTMLAnchorElement> & { href: string; ref?: Ref<HTMLAnchorElement> }) {
    return <Link {...(props as InertiaLinkProps)} />;
}
