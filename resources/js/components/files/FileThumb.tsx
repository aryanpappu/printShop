import ArticleOutlinedIcon from '@mui/icons-material/ArticleOutlined';
import PictureAsPdfOutlinedIcon from '@mui/icons-material/PictureAsPdfOutlined';
import SlideshowOutlinedIcon from '@mui/icons-material/SlideshowOutlined';
import Box from '@mui/material/Box';
import { useEffect, useRef, useState } from 'react';

import { pdfThumbnail } from '@/lib/thumbnails';
import type { ThumbnailSource } from '@/lib/thumbnails';

export type FileThumbKind = 'pdf' | 'word' | 'slides';

const icons = {
    pdf: { icon: <PictureAsPdfOutlinedIcon />, bg: '#fef2f2', color: '#b91c1c' },
    word: { icon: <ArticleOutlinedIcon />, bg: '#eff6ff', color: '#1d4ed8' },
    slides: { icon: <SlideshowOutlinedIcon />, bg: '#fff7ed', color: '#c2410c' },
};

/** officeKind tells a Word-like file from a slide deck by its content type. */
export function officeKind(contentType: string): FileThumbKind {
    return /presentation|powerpoint/.test(contentType) ? 'slides' : 'word';
}

/**
 * FileThumb shows a small picture of a file: a photo as itself, a PDF (or a
 * Word/PowerPoint file's PDF) as its first page once drawn, and otherwise an
 * icon for the kind of file. Drawing starts when the thumbnail scrolls into
 * view.
 */
export default function FileThumb({
    image,
    pdf,
    kind = 'pdf',
    size = 44,
}: {
    /** An image URL (an object URL of the customer's photo, or a staff file link). */
    image?: string;
    /** The PDF to draw the first page of. */
    pdf?: ThumbnailSource;
    kind?: FileThumbKind;
    size?: number;
}) {
    const box = useRef<HTMLDivElement>(null);
    const [visible, setVisible] = useState(false);
    const [drawn, setDrawn] = useState<string | null>(null);
    const key = pdf?.key;

    useEffect(() => {
        const element = box.current;
        if (!element || visible || !key) return;
        if (typeof IntersectionObserver !== 'function') {
            setVisible(true);
            return;
        }
        const observer = new IntersectionObserver((entries) => {
            if (entries.some((e) => e.isIntersecting)) {
                setVisible(true);
                observer.disconnect();
            }
        });
        observer.observe(element);
        return () => observer.disconnect();
    }, [visible, key]);

    useEffect(() => {
        if (!visible || !pdf) return;
        let current = true;
        void pdfThumbnail(pdf).then((url) => {
            if (current) setDrawn(url);
        });
        return () => {
            current = false;
        };
        // A new source object for the same key gets the cached thumbnail.
    }, [visible, pdf]);

    const src = image ?? drawn;
    const style = icons[kind];

    return (
        <Box
            ref={box}
            sx={{
                display: 'grid',
                placeItems: 'center',
                width: size,
                height: size,
                flexShrink: 0,
                overflow: 'hidden',
                borderRadius: 2,
                bgcolor: src ? 'grey.100' : style.bg,
                color: style.color,
                border: src && !image ? 1 : 0,
                borderColor: 'grey.300',
            }}
        >
            {src ? (
                <Box
                    component="img"
                    src={src}
                    alt=""
                    sx={{
                        display: 'block',
                        width: '100%',
                        height: '100%',
                        objectFit: image ? 'cover' : 'contain',
                        objectPosition: 'top',
                        bgcolor: 'common.white',
                    }}
                />
            ) : (
                style.icon
            )}
        </Box>
    );
}
