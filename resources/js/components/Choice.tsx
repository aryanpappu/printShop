import CheckCircleIcon from '@mui/icons-material/CheckCircle';
import Box from '@mui/material/Box';
import ButtonBase from '@mui/material/ButtonBase';
import Typography from '@mui/material/Typography';
import type { ReactNode } from 'react';

interface Props {
    selected: boolean;
    onSelect: () => void;
    title: ReactNode;
    hint?: ReactNode;
    badge?: ReactNode;
    disabled?: boolean;
}

// A large tappable option card, used for paper size, colour, sides and order mode.
export default function Choice({ selected, onSelect, title, hint, badge, disabled }: Props) {
    return (
        <ButtonBase
            onClick={onSelect}
            disabled={disabled}
            aria-pressed={selected}
            sx={{
                position: 'relative',
                display: 'flex',
                flexDirection: 'column',
                alignItems: 'flex-start',
                width: '100%',
                height: '100%',
                textAlign: 'left',
                px: 2,
                py: 1.5,
                borderRadius: 3,
                border: 2,
                borderColor: selected ? 'primary.main' : 'grey.300',
                bgcolor: selected ? 'rgba(23, 89, 93, 0.06)' : 'background.paper',
                opacity: disabled ? 0.5 : 1,
                transition: 'border-color .15s, background-color .15s',
                '&:hover': { borderColor: selected ? 'primary.main' : 'grey.400' },
            }}
        >
            <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, pr: 3 }}>
                <Typography fontWeight={600}>{title}</Typography>
                {badge}
            </Box>
            {hint && (
                <Typography variant="caption" color="text.secondary">
                    {hint}
                </Typography>
            )}
            {selected && (
                <CheckCircleIcon color="primary" fontSize="small" sx={{ position: 'absolute', top: 8, right: 8 }} />
            )}
        </ButtonBase>
    );
}
