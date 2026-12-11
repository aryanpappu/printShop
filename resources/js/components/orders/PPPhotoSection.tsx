import AddIcon from '@mui/icons-material/Add';
import CloseIcon from '@mui/icons-material/Close';
import FaceOutlinedIcon from '@mui/icons-material/FaceOutlined';
import RefreshIcon from '@mui/icons-material/Refresh';
import RemoveIcon from '@mui/icons-material/Remove';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import CircularProgress from '@mui/material/CircularProgress';
import IconButton from '@mui/material/IconButton';
import Stack from '@mui/material/Stack';
import Typography from '@mui/material/Typography';
import { useRef } from 'react';
import type { ChangeEvent } from 'react';

import Choice from '@/components/Choice';
import { useT } from '@/i18n';
import { npr } from '@/lib/format';
import { ppPhotoCost } from '@/lib/pricing';
import { acceptList, photoTypes } from '@/lib/uploads';
import type { PPPhotoOptions } from '@/types';

export interface PPPhotoEntry {
    name: string;
    preview?: string;
    uploaded: boolean;
    error?: string;
    canRetry: boolean;
    preparing?: boolean;
    progress: number;
}

/**
 * PPPhotoSection lets a customer order passport-size photos (35 × 45 mm):
 * one photo, 8 or 16 copies on each A4 sheet, and how many sheets. The
 * preview crops the photo's centre the way the print-ready sheet does.
 */
export default function PPPhotoSection({
    options,
    setPrice,
    photo,
    perSheet,
    sheets,
    disabled,
    errors,
    onPick,
    onRemove,
    onRetry,
    onPerSheet,
    onSheets,
}: {
    options: PPPhotoOptions;
    setPrice: number;
    photo: PPPhotoEntry | null;
    perSheet: number;
    sheets: number;
    disabled: boolean;
    errors: string[];
    onPick: (event: ChangeEvent<HTMLInputElement>) => void;
    onRemove: () => void;
    onRetry: () => void;
    onPerSheet: (perSheet: number) => void;
    onSheets: (sheets: number) => void;
}) {
    const { t, digits } = useT();
    const input = useRef<HTMLInputElement>(null);
    const photosPerSet = options.photos_per_set;
    const busy = photo && !photo.uploaded && !photo.error;

    return (
        <Box>
            <input ref={input} type="file" accept={acceptList(photoTypes)} hidden onChange={onPick} />
            {photo ? (
                <Card sx={{ p: 1.5, borderRadius: 4 }}>
                    <Stack direction="row" spacing={2} alignItems="flex-start">
                        <Box
                            sx={{
                                position: 'relative',
                                width: 70,
                                aspectRatio: `${options.width_mm} / ${options.height_mm}`,
                                flexShrink: 0,
                                overflow: 'hidden',
                                borderRadius: 1,
                                bgcolor: 'grey.100',
                                outline: 1,
                                outlineColor: 'grey.300',
                            }}
                        >
                            {photo.preview && (
                                <Box
                                    component="img"
                                    src={photo.preview}
                                    alt={t('pp.preview_alt')}
                                    sx={{ display: 'block', width: '100%', height: '100%', objectFit: 'cover' }}
                                />
                            )}
                            {busy && (
                                <Box
                                    sx={{
                                        position: 'absolute',
                                        inset: 0,
                                        display: 'grid',
                                        placeItems: 'center',
                                        bgcolor: 'rgba(255, 255, 255, 0.6)',
                                    }}
                                >
                                    <CircularProgress
                                        size={22}
                                        variant={photo.preparing ? 'indeterminate' : 'determinate'}
                                        value={Math.max(5, photo.progress * 100)}
                                        aria-label={
                                            photo.preparing ? t('order.preparing_photo') : t('order.uploading_short')
                                        }
                                    />
                                </Box>
                            )}
                        </Box>
                        <Box sx={{ flex: 1, minWidth: 0 }}>
                            <Stack direction="row" spacing={1} alignItems="center">
                                <Typography variant="body2" fontWeight={600} noWrap sx={{ flex: 1 }} title={photo.name}>
                                    {photo.name}
                                </Typography>
                                <IconButton
                                    size="small"
                                    onClick={onRemove}
                                    aria-label={t('pp.remove')}
                                    sx={{ color: 'text.disabled', '&:hover': { color: 'error.main' } }}
                                >
                                    <CloseIcon fontSize="small" />
                                </IconButton>
                            </Stack>
                            <Typography variant="caption" color="text.secondary" component="p">
                                {t('pp.crop_hint')}
                            </Typography>
                            {photo.error && (
                                <Stack direction="row" spacing={1} alignItems="center" sx={{ mt: 0.5 }}>
                                    <Typography variant="caption" color="error" component="p" sx={{ flex: 1 }}>
                                        {photo.error}
                                    </Typography>
                                    {photo.canRetry && (
                                        <Button size="small" startIcon={<RefreshIcon />} onClick={onRetry}>
                                            {t('common.retry')}
                                        </Button>
                                    )}
                                </Stack>
                            )}
                        </Box>
                    </Stack>

                    <Box
                        sx={{
                            mt: 2,
                            display: 'grid',
                            gridTemplateColumns: `repeat(${options.per_sheet.length}, minmax(0, 1fr))`,
                            gap: 1,
                        }}
                    >
                        {options.per_sheet.map((count) => (
                            <Choice
                                key={count}
                                selected={perSheet === count}
                                onSelect={() => onPerSheet(count)}
                                title={t('order.photo_count', { count })}
                                hint={t('pp.per_sheet', { price: npr(ppPhotoCost(setPrice, count, 1)) })}
                            />
                        ))}
                    </Box>

                    <Stack direction="row" alignItems="center" spacing={1} sx={{ mt: 2 }}>
                        <Typography variant="body2" sx={{ flex: 1 }}>
                            {t('pp.sheets')}
                        </Typography>
                        <IconButton
                            onClick={() => onSheets(sheets - 1)}
                            disabled={sheets <= 1}
                            aria-label={t('pp.sheet_fewer')}
                            sx={{ border: 1, borderColor: 'grey.300', width: 44, height: 44 }}
                        >
                            <RemoveIcon />
                        </IconButton>
                        <Typography aria-live="polite" sx={{ minWidth: 28, textAlign: 'center', fontWeight: 700 }}>
                            {digits(String(sheets))}
                        </Typography>
                        <IconButton
                            onClick={() => onSheets(sheets + 1)}
                            disabled={sheets >= options.max_sheets}
                            aria-label={t('pp.sheet_more')}
                            sx={{ border: 1, borderColor: 'grey.300', width: 44, height: 44 }}
                        >
                            <AddIcon />
                        </IconButton>
                    </Stack>

                    <Typography variant="body2" color="text.secondary" sx={{ mt: 1.5 }}>
                        {t('pp.summary', {
                            photos: perSheet * sheets,
                            sets: t('pp.set_count', { count: (perSheet / photosPerSet) * sheets }),
                            per: photosPerSet,
                        })}{' '}
                        ·{' '}
                        <Box component="strong" sx={{ color: 'text.primary' }}>
                            {npr(ppPhotoCost(setPrice, perSheet, sheets))}
                        </Box>
                    </Typography>
                </Card>
            ) : (
                <Button
                    fullWidth
                    variant="outlined"
                    disabled={disabled}
                    onClick={() => input.current?.click()}
                    startIcon={<FaceOutlinedIcon />}
                    sx={{
                        py: 2,
                        borderRadius: 4,
                        borderWidth: 2,
                        borderStyle: 'dashed',
                        bgcolor: 'background.paper',
                        fontSize: 15,
                        '&:hover': { borderWidth: 2, borderStyle: 'dashed' },
                        '&.Mui-disabled': { borderWidth: 2, borderStyle: 'dashed' },
                    }}
                >
                    {t('pp.choose')}
                </Button>
            )}
            {errors.map((message) => (
                <Typography key={message} variant="body2" color="error" sx={{ mt: 1 }}>
                    {message}
                </Typography>
            ))}
        </Box>
    );
}
