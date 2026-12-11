import { Link } from '@inertiajs/react';
import AppBar from '@mui/material/AppBar';
import Box from '@mui/material/Box';
import Container from '@mui/material/Container';
import Toolbar from '@mui/material/Toolbar';
import Typography from '@mui/material/Typography';
import type { ReactNode } from 'react';

import LanguageMenu from '@/components/LanguageMenu';
import Logo from '@/components/Logo';
import { useT } from '@/i18n';

export default function PublicLayout({ children, title }: { children: ReactNode; title?: ReactNode }) {
    useT();

    return (
        <Box sx={{ minHeight: '100vh', bgcolor: 'background.default' }}>
            <AppBar position="sticky" color="inherit" elevation={0} sx={{ borderBottom: 1, borderColor: 'divider' }}>
                <Container maxWidth="sm">
                    <Toolbar disableGutters sx={{ justifyContent: 'space-between', gap: 2 }}>
                        <Link href="/" style={{ textDecoration: 'none' }}>
                            <Logo />
                        </Link>
                        <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, minWidth: 0 }}>
                            {title && (
                                <Typography variant="body2" color="text.secondary" noWrap>
                                    {title}
                                </Typography>
                            )}
                            <LanguageMenu />
                        </Box>
                    </Toolbar>
                </Container>
            </AppBar>
            <Container maxWidth="sm" sx={{ py: 3 }}>
                {children}
            </Container>
        </Box>
    );
}
