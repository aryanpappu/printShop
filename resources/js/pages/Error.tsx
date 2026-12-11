import { Head, Link } from '@inertiajs/react';
import type { InertiaLinkProps } from '@inertiajs/react';
import HomeOutlinedIcon from '@mui/icons-material/HomeOutlined';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import Typography from '@mui/material/Typography';
import type { AnchorHTMLAttributes, Ref } from 'react';

import PublicLayout from '@/layouts/PublicLayout';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

const titles: Record<number, string> = {
    403: "You can't open this page",
    404: "We couldn't find this page",
    410: 'This is no longer available',
    419: 'This page expired',
    429: 'Too many tries',
    500: 'Something went wrong',
    503: 'Back soon',
};

const explanations: Record<number, string> = {
    403: "Your account doesn't have access to this page.",
    404: 'The link may be mistyped, or the page may have moved. If you scanned a shop’s QR code, please scan it again.',
    410: 'It was removed after the order was finished.',
    419: 'Please go back, reload the page and try again.',
    429: 'Please wait a minute and try again.',
    500: 'The problem is on our side. Please try again in a moment.',
    503: 'We are doing some maintenance. Please try again in a few minutes.',
};

// The plain status texts the framework sends when a handler gave no message
// of its own; a handler's own message, such as why a file is gone, is shown.
const generic =
    /^(not found|forbidden|unauthorized|gone|page expired|too many requests|service unavailable|(internal )?server error|bad request|method not allowed)\.?$/i;

export default function Error({ error }: Props) {
    const title = titles[error.status] ?? (error.status >= 500 ? titles[500] : 'Something went wrong');
    const own = error.status < 500 && error.message && !generic.test(error.message.trim()) ? error.message : undefined;
    const explanation = own ?? explanations[error.status] ?? (error.status >= 500 ? explanations[500] : undefined);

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
                            Go to the home page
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
