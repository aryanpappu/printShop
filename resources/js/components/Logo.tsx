import Box from '@mui/material/Box';

export default function Logo({ color = 'primary.dark' }: { color?: string }) {
    return (
        <Box
            component="span"
            sx={{ display: 'inline-flex', alignItems: 'center', gap: 1, fontWeight: 700, fontSize: 20, color }}
        >
            <svg viewBox="0 0 32 32" width="28" height="28" aria-hidden="true">
                <rect x="4" y="11" width="24" height="12" rx="3" fill="#17595d" />
                <rect x="9" y="4" width="14" height="9" rx="1.5" fill="#fff" stroke="#17595d" strokeWidth="2" />
                <rect x="9" y="19" width="14" height="9" rx="1.5" fill="#f4a52a" stroke="#17595d" strokeWidth="2" />
                <circle cx="24" cy="15.5" r="1.3" fill="#f4a52a" />
            </svg>
            Chhapo
        </Box>
    );
}
