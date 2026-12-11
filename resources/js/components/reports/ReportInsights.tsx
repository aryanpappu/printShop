import Box from '@mui/material/Box';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import Stack from '@mui/material/Stack';
import Typography from '@mui/material/Typography';
import type { ReactNode } from 'react';

import { quantityLabel } from '@/lib/counter';
import { bindingLabels, colorLabels, npr, paperLabels, sidesLabels } from '@/lib/format';
import type { ReportInsights as Insights } from '@/types/reports';

const number = new Intl.NumberFormat('en-IN');
const weekdays = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];

function hourLabel(hour: number) {
    const h = hour % 12 === 0 ? 12 : hour % 12;
    return `${h}${hour < 12 ? 'am' : 'pm'}`;
}

/** Busy hours and weekdays, and what customers choose most. */
export default function ReportInsights({ insights }: { insights?: Insights }) {
    if (!insights) return null;

    const hours = insights.hours.map((orders, hour) => ({ label: hourLabel(hour), orders }));
    // Only the hours the shop is busy at all, so a 7am to 8pm shop doesn't
    // show a row of empty night hours.
    const first = hours.findIndex((h) => h.orders > 0);
    const last = hours.length - 1 - [...hours].reverse().findIndex((h) => h.orders > 0);
    const shownHours = first === -1 ? [] : hours.slice(first, last + 1);
    const days = insights.weekdays.map((orders, day) => ({ label: weekdays[day], orders }));
    const totalOrders = insights.online + insights.counter;

    return (
        <Box component="section" sx={{ mt: 4 }}>
            <Typography variant="h6" component="h2">
                Busy times and popular choices
            </Typography>
            <Typography variant="body2" color="text.secondary" sx={{ mb: 1.5 }}>
                In Nepal time. Busy times and where orders came from count every order placed; choices leave cancelled
                orders out.
            </Typography>

            <Box
                sx={{
                    display: 'grid',
                    gap: 2,
                    gridTemplateColumns: { xs: 'minmax(0, 1fr)', md: 'repeat(2, minmax(0, 1fr))' },
                }}
            >
                <Panel title="Orders by hour">
                    {shownHours.length === 0 ? (
                        <Empty />
                    ) : (
                        <Columns bars={shownHours.map((h) => ({ label: h.label, value: h.orders }))} />
                    )}
                </Panel>
                <Panel title="Orders by weekday">
                    {totalOrders === 0 && days.every((d) => d.orders === 0) ? (
                        <Empty />
                    ) : (
                        <Columns bars={days.map((d) => ({ label: d.label, value: d.orders }))} />
                    )}
                </Panel>
                <Panel title="Top print choices" caption="By pages printed (pages × copies)">
                    {insights.options.length === 0 ? (
                        <Empty />
                    ) : (
                        <Bars
                            rows={insights.options.map((o) => ({
                                label: `${paperLabels[o.paper_size]} · ${colorLabels[o.color_mode]} · ${sidesLabels[o.sides]}`,
                                value: o.pages,
                                detail: `${number.format(o.pages)} pages · ${number.format(o.files)} files`,
                            }))}
                        />
                    )}
                </Panel>
                <Panel title="Binding" caption="Copies bound">
                    {insights.bindings.length === 0 ? (
                        <Empty text="No binding in these days." />
                    ) : (
                        <Bars
                            rows={insights.bindings.map((b) => ({
                                label: bindingLabels[b.binding] ?? b.binding,
                                value: b.copies,
                                detail: number.format(b.copies),
                            }))}
                        />
                    )}
                </Panel>
                <Panel title="Top services">
                    {insights.services.length === 0 ? (
                        <Empty text="No services sold in these days." />
                    ) : (
                        <Bars
                            rows={insights.services.map((s) => ({
                                label: s.name,
                                value: s.amount_paisa,
                                detail: `${quantityLabel(s.quantity, s.unit)} · ${npr(s.amount_paisa)}`,
                            }))}
                        />
                    )}
                </Panel>
                <Panel title="Where orders came from">
                    <Stack spacing={0.75}>
                        <Fact label="QR (online)" value={number.format(insights.online)} />
                        <Fact label="Counter" value={number.format(insights.counter)} />
                        <Fact label="Discounts given" value={npr(insights.discount_paisa)} />
                        <Fact label="Student orders" value={number.format(insights.student_orders)} />
                    </Stack>
                </Panel>
            </Box>
        </Box>
    );
}

function Panel({ title, caption, children }: { title: string; caption?: string; children: ReactNode }) {
    return (
        <Card variant="outlined">
            <CardContent>
                <Typography variant="subtitle2" component="h3">
                    {title}
                </Typography>
                {caption && (
                    <Typography variant="caption" color="text.secondary" component="p">
                        {caption}
                    </Typography>
                )}
                <Box sx={{ mt: 1.5 }}>{children}</Box>
            </CardContent>
        </Card>
    );
}

function Empty({ text = 'No orders in these days.' }: { text?: string }) {
    return (
        <Typography variant="body2" color="text.disabled">
            {text}
        </Typography>
    );
}

function Fact({ label, value }: { label: string; value: string }) {
    return (
        <Stack direction="row" justifyContent="space-between">
            <Typography variant="body2" color="text.secondary">
                {label}
            </Typography>
            <Typography variant="body2" sx={{ fontWeight: 600 }}>
                {value}
            </Typography>
        </Stack>
    );
}

/** Vertical bars, for hours and weekdays. */
function Columns({ bars }: { bars: { label: string; value: number }[] }) {
    const max = Math.max(1, ...bars.map((b) => b.value));
    const peak = Math.max(...bars.map((b) => b.value));

    return (
        <Box
            role="img"
            aria-label={bars.map((b) => `${b.label}: ${b.value}`).join(', ')}
            sx={{ display: 'flex', alignItems: 'flex-end', gap: 0.5, height: 140, overflowX: 'auto' }}
        >
            {bars.map((bar) => (
                <Box
                    key={bar.label}
                    sx={{
                        flex: '1 0 22px',
                        display: 'flex',
                        flexDirection: 'column',
                        alignItems: 'center',
                        justifyContent: 'flex-end',
                        height: '100%',
                    }}
                >
                    <Typography variant="caption" sx={{ fontSize: 10, color: 'text.secondary' }}>
                        {bar.value > 0 ? bar.value : ''}
                    </Typography>
                    <Box
                        sx={{
                            width: '100%',
                            height: `${(bar.value / max) * 100}%`,
                            minHeight: bar.value > 0 ? 3 : 0,
                            maxHeight: 'calc(100% - 34px)',
                            bgcolor: bar.value === peak && peak > 0 ? 'secondary.main' : 'primary.main',
                            borderRadius: '4px 4px 0 0',
                        }}
                    />
                    <Typography variant="caption" sx={{ fontSize: 10, mt: 0.25, whiteSpace: 'nowrap' }}>
                        {bar.label}
                    </Typography>
                </Box>
            ))}
        </Box>
    );
}

/** Horizontal bars, for ranked choices. */
function Bars({ rows }: { rows: { label: string; value: number; detail: string }[] }) {
    const max = Math.max(1, ...rows.map((r) => r.value));

    return (
        <Stack spacing={1}>
            {rows.map((row) => (
                <Box key={row.label}>
                    <Stack direction="row" justifyContent="space-between" spacing={1}>
                        <Typography variant="body2" noWrap sx={{ minWidth: 0 }}>
                            {row.label}
                        </Typography>
                        <Typography variant="body2" color="text.secondary" sx={{ flexShrink: 0 }}>
                            {row.detail}
                        </Typography>
                    </Stack>
                    <Box sx={{ mt: 0.5, height: 6, borderRadius: 3, bgcolor: 'action.hover' }}>
                        <Box
                            sx={{
                                width: `${(row.value / max) * 100}%`,
                                height: '100%',
                                borderRadius: 3,
                                bgcolor: 'primary.main',
                            }}
                        />
                    </Box>
                </Box>
            ))}
        </Stack>
    );
}
