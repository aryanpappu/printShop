import { router } from '@inertiajs/react';
import CheckIcon from '@mui/icons-material/Check';
import TranslateIcon from '@mui/icons-material/Translate';
import Button from '@mui/material/Button';
import Divider from '@mui/material/Divider';
import FormControlLabel from '@mui/material/FormControlLabel';
import ListItemIcon from '@mui/material/ListItemIcon';
import ListItemText from '@mui/material/ListItemText';
import Menu from '@mui/material/Menu';
import MenuItem from '@mui/material/MenuItem';
import Switch from '@mui/material/Switch';
import ToggleButton from '@mui/material/ToggleButton';
import ToggleButtonGroup from '@mui/material/ToggleButtonGroup';
import { useState } from 'react';

import { chooseLocale, setNepaliDigits, useT } from '@/i18n';
import type { Locale } from '@/i18n';

/** Each language named in itself, so anyone can find their own. */
const names: Record<Locale, string> = { en: 'English', ne: 'नेपाली' };
const short: Record<Locale, string> = { en: 'EN', ne: 'नेपाली' };

function choose(locale: Locale) {
    chooseLocale(locale, () => router.reload());
}

/**
 * The language menu in the top bar: English or नेपाली, and whether numbers
 * show in Nepali digits. The choice is remembered (the lang cookie, and the
 * browser for the numbers).
 */
export default function LanguageMenu() {
    const { t, locale, nepaliNumbers } = useT();
    const [anchor, setAnchor] = useState<HTMLElement | null>(null);

    return (
        <>
            <Button
                size="small"
                color="inherit"
                startIcon={<TranslateIcon />}
                aria-label={t('language.menu')}
                aria-haspopup="menu"
                aria-expanded={anchor !== null}
                onClick={(event) => setAnchor(event.currentTarget)}
                sx={{ flexShrink: 0, textTransform: 'none' }}
            >
                {short[locale]}
            </Button>
            <Menu anchorEl={anchor} open={anchor !== null} onClose={() => setAnchor(null)}>
                {(['en', 'ne'] as Locale[]).map((option) => (
                    <MenuItem
                        key={option}
                        lang={option}
                        selected={option === locale}
                        onClick={() => {
                            setAnchor(null);
                            if (option !== locale) choose(option);
                        }}
                    >
                        <ListItemIcon>{option === locale && <CheckIcon fontSize="small" />}</ListItemIcon>
                        <ListItemText primary={names[option]} />
                    </MenuItem>
                ))}
                <Divider />
                <MenuItem onClick={() => setNepaliDigits(!nepaliNumbers)}>
                    <ListItemText
                        primary={t('language.nepali_numbers')}
                        secondary={t('language.nepali_numbers_hint')}
                    />
                    <Switch
                        edge="end"
                        size="small"
                        checked={nepaliNumbers}
                        onClick={(event) => event.stopPropagation()}
                        onChange={(event) => setNepaliDigits(event.target.checked)}
                        slotProps={{ input: { 'aria-label': t('language.nepali_numbers'), tabIndex: -1 } }}
                    />
                </MenuItem>
            </Menu>
        </>
    );
}

/**
 * The same choice as two buttons, for the staff "More" sheet on phones.
 */
export function LanguageToggle() {
    const { t, locale, nepaliNumbers } = useT();

    return (
        <>
            <ToggleButtonGroup
                exclusive
                size="small"
                value={locale}
                aria-label={t('language.menu')}
                onChange={(_, value: Locale | null) => {
                    if (value && value !== locale) choose(value);
                }}
            >
                <ToggleButton value="en" lang="en" sx={{ px: 2 }}>
                    EN
                </ToggleButton>
                <ToggleButton value="ne" lang="ne" sx={{ px: 2 }}>
                    नेपाली
                </ToggleButton>
            </ToggleButtonGroup>
            <FormControlLabel
                sx={{ ml: 0, mt: 1 }}
                control={
                    <Switch
                        size="small"
                        checked={nepaliNumbers}
                        onChange={(event) => setNepaliDigits(event.target.checked)}
                    />
                }
                label={t('language.nepali_numbers')}
            />
        </>
    );
}
