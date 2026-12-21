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
import { compact } from "./format"

const config = {
    now: { label: "Now", color: "var(--series-1)" },
    then: { label: "Then", color: "var(--series-8)" },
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
        label: metric === "avg_time_s"
            ? `${fmt(b.lo)} - ${fmt(b.hi)}`
            : `${compact.format(b.lo)} - ${compact.format(b.hi)} ${METRIC_META[metric].type}`
    }))

    return (
        <ChartContainer config={config} className="aspect-auto h-72 w-full">
            <BarChart data={data} barGap={0} margin={{ left: -12, right: 4 }}>
                <CartesianGrid />
                <XAxis
                    dataKey="lo"
                    tickMargin={8}
                    minTickGap={24}
                    tickFormatter={(v: number) => metric === "avg_time_s" ? fmt(v) : compact.format(v)}
                />
                <YAxis
                    allowDecimals={false}
                    width={40}
                />
                <ChartTooltip
                    content={
                        <ChartTooltipContent
                            labelFormatter={(_, p) => p?.[0]?.payload?.label}
                            indicator="dot"
                        />
                    }
                />

                {/* side by side, not stacked: both bars count the same users */}
                {hasBaseline && <Bar dataKey="then" fill="var(--color-then)" />}
                <Bar dataKey="now" fill="var(--color-now)" />

                {hasBaseline && (
                    <ChartLegend
                        itemSorter={null}
                        content={<ChartLegendContent />}
                    />
                )}
            </BarChart>
        </ChartContainer>
    )
}
