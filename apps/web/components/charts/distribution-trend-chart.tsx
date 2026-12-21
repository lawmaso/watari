"use client"

import {
    Area,
    CartesianGrid,
    ComposedChart,
    Line,
    XAxis,
    YAxis,
} from "recharts"

import {
    ChartContainer,
    ChartLegend,
    ChartLegendContent,
    ChartTooltip,
    ChartTooltipContent,
    type ChartConfig,
} from "@/components/ui/chart"
import { METRIC_META } from "@/lib/analytics/metrics"
import { formatInstant } from "@/lib/analytics/range"
import type { Metric, SeriesPoint } from "@/lib/analytics/types"

import { ChartEmpty } from "./chart-card"
import { compact, timeTickFormat } from "./format"

const config = {
    outer: { label: "p10-p90", color: "var(--seq-1)" },
    inner: { label: "p25-p75", color: "var(--seq-2)" },
    median: { label: "p50", color: "var(--seq-3)" },
} satisfies ChartConfig

/** The spread of a metric across users, bucket by bucket (`leaderboard_series`). */
export function DistributionTrendChart({
    series,
    metric,
    from,
    to,
}: {
    series: SeriesPoint[]
    metric: Metric
    from: string
    to: string
}) {
    if (series.length === 0)
        return <ChartEmpty>No scrapes in this range.</ChartEmpty>
    const meta = METRIC_META[metric]
    const data = series.map((p) => ({
        bucket: p.bucket,
        outer: [p.p10, p.p90],
        inner: [p.p25, p.p75],
        median: p.median,
    }))
    const tick = timeTickFormat(from, to)

    return (
        <ChartContainer config={config} className="aspect-auto h-72 w-full">
            <ComposedChart data={data} margin={{ left: 0, right: 8 }}>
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
                    reversed={metric === "rank"}
                    tickFormatter={(v: number) =>
                        metric === "avg_time_s"
                            ? meta.format(v)
                            : compact.format(v)
                    }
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
                                            className="size-2.5 shrink-0 rounded-[2px]"
                                            style={{ background: item.color }}
                                        />
                                        {
                                            config[name as keyof typeof config]
                                                ?.label
                                        }
                                    </span>
                                    <span className="font-mono font-medium text-foreground tabular-nums">
                                        {Array.isArray(value)
                                            ? `${meta.format(Number(value[0]))} – ${meta.format(Number(value[1]))}`
                                            : meta.format(Number(value))}
                                    </span>
                                </div>
                            )}
                        />
                    }
                />
                <Area
                    dataKey="outer"
                    type="monotone"
                    fill="var(--color-outer)"
                    stroke="none"
                    fillOpacity={0.7}
                    isAnimationActive={false}
                />
                <Area
                    dataKey="inner"
                    type="monotone"
                    fill="var(--color-inner)"
                    stroke="none"
                    fillOpacity={0.8}
                    isAnimationActive={false}
                />
                <Line
                    dataKey="median"
                    type="monotone"
                    stroke="var(--color-median)"
                    strokeWidth={2}
                    dot={false}
                    isAnimationActive={false}
                />
                <ChartLegend
                    itemSorter={null}
                    content={<ChartLegendContent />}
                />
            </ComposedChart>
        </ChartContainer>
    )
}
