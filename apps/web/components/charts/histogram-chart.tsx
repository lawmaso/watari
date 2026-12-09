"use client"

import { Bar, BarChart, CartesianGrid, XAxis, YAxis } from "recharts"

import {
    ChartContainer,
    ChartLegend,
    ChartLegendContent,
    ChartTooltip,
    ChartTooltipContent,
    type ChartConfig,
} from "@/components/ui/chart"
import { METRIC_META } from "@/lib/analytics/metrics"
import type { HistogramBin, Metric } from "@/lib/analytics/types"

import { ChartEmpty } from "./chart-card"

const config = {
    now: { label: "Snapshot", color: "var(--series-1)" },
    then: { label: "Baseline", color: "var(--muted-foreground)" },
} satisfies ChartConfig

/** How many users fall in each value range, now vs the baseline (shared bins). */
export function HistogramChart({
    bins,
    metric,
    hasBaseline,
}: {
    bins: HistogramBin[]
    metric: Metric
    hasBaseline: boolean
}) {
    if (bins.length === 0) return <ChartEmpty>No values to bin.</ChartEmpty>
    const fmt = METRIC_META[metric].format
    const data = bins.map((b) => ({
        ...b,
        label: `${fmt(b.lo)} – ${fmt(b.hi)}`,
    }))

    return (
        <ChartContainer config={config} className="aspect-auto h-72 w-full">
            <BarChart data={data} barGap={2} margin={{ left: -12, right: 4 }}>
                <CartesianGrid vertical={false} />
                <XAxis
                    dataKey="lo"
                    tickLine={false}
                    axisLine={false}
                    tickMargin={8}
                    minTickGap={24}
                    tickFormatter={(v: number) => fmt(v)}
                />
                <YAxis
                    tickLine={false}
                    axisLine={false}
                    allowDecimals={false}
                    width={40}
                />
                <ChartTooltip
                    cursor={false}
                    content={
                        <ChartTooltipContent
                            labelFormatter={(_, p) => p?.[0]?.payload?.label}
                            indicator="dot"
                        />
                    }
                />
                {hasBaseline && (
                    <Bar
                        dataKey="then"
                        fill="var(--color-then)"
                        fillOpacity={0.35}
                        radius={[4, 4, 0, 0]}
                    />
                )}
                <Bar
                    dataKey="now"
                    fill="var(--color-now)"
                    radius={[4, 4, 0, 0]}
                />
                {hasBaseline && (
                    <ChartLegend content={<ChartLegendContent />} />
                )}
            </BarChart>
        </ChartContainer>
    )
}
