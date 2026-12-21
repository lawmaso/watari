"use client"

import { CartesianGrid, Line, LineChart, XAxis, YAxis } from "recharts"

import {
    ChartContainer,
    ChartLegend,
    ChartLegendContent,
    ChartTooltip,
    ChartTooltipContent,
    type ChartConfig,
} from "@/components/ui/chart"
import { formatInstant } from "@/lib/analytics/range"
import type { SeriesPoint } from "@/lib/analytics/types"

import { ChartEmpty } from "./chart-card"
import { compact, timeTickFormat } from "./format"

const config = {
    top1: { label: "Top 1", color: "var(--series-1)" },
    top10: { label: "Top 10", color: "var(--series-2)" },
    top25: { label: "Top 25", color: "var(--series-3)" },
    top50: { label: "Top 50", color: "var(--series-4)" },
} satisfies ChartConfig

const points = new Intl.NumberFormat("en-US")

/** Points needed to hold each tier of the leaderboard over time. */
export function CutoffChart({
    series,
    from,
    to,
}: {
    series: SeriesPoint[]
    from: string
    to: string
}) {
    if (series.length === 0)
        return <ChartEmpty>No scrapes in this range.</ChartEmpty>
    const tick = timeTickFormat(from, to)

    return (
        <ChartContainer config={config} className="aspect-auto h-72 w-full">
            <LineChart data={series} margin={{ left: 0, right: 8 }}>
                <CartesianGrid vertical={false} />
                <XAxis
                    dataKey="bucket"
                    tickLine={false}
                    axisLine={false}
                    tickMargin={8}
                    minTickGap={32}
                    tickFormatter={tick}
                />
                <YAxis
                    tickLine={false}
                    axisLine={false}
                    width={48}
                    tickFormatter={(v: number) => compact.format(v)}
                />
                <ChartTooltip
                    content={
                        <ChartTooltipContent
                            indicator="line"
                            labelFormatter={(_, p) =>
                                p?.[0]?.payload?.bucket
                                    ? `${formatInstant(p[0].payload.bucket, "MMM d, yyyy HH:mm")} ET`
                                    : ""
                            }
                            formatter={(value, name, item) => (
                                <div className="flex w-full items-center justify-between gap-4">
                                    <span className="flex items-center gap-1.5 text-muted-foreground">
                                        <span
                                            className="h-0.5 w-3 shrink-0"
                                            style={{ background: item.color }}
                                        />
                                        {
                                            config[name as keyof typeof config]
                                                ?.label
                                        }
                                    </span>
                                    <span className="font-mono font-medium text-foreground tabular-nums">
                                        {points.format(Number(value))} pts
                                    </span>
                                </div>
                            )}
                        />
                    }
                />
                {(Object.keys(config) as (keyof typeof config)[]).map((k) => (
                    <Line
                        key={k}
                        dataKey={k}
                        type="monotone"
                        stroke={`var(--color-${k})`}
                        strokeWidth={2}
                        dot={false}
                        connectNulls={false}
                        isAnimationActive={false}
                    />
                ))}
                <ChartLegend
                    itemSorter={null}
                    content={
                        <ChartLegendContent className="flex-wrap gap-y-1" />
                    }
                />
            </LineChart>
        </ChartContainer>
    )
}
