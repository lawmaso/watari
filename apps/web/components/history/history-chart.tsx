"use client"

import { CartesianGrid, Line, LineChart, XAxis, YAxis } from "recharts"

import { ChartEmpty } from "@/components/charts/chart-card"
import { compactTick, timeTickFormat } from "@/components/charts/format"
import {
    ChartContainer,
    ChartLegend,
    ChartLegendContent,
    ChartTooltip,
    ChartTooltipContent,
    type ChartConfig,
} from "@/components/ui/chart"
import { type HistorySeries } from "@/lib/analytics/history"
import { METRIC_META } from "@/lib/analytics/metrics"
import { formatInstant } from "@/lib/analytics/range"
import type { Metric } from "@/lib/analytics/types"
import { cn } from "@/lib/utils"

/**
 * A metric per user over time. Buckets where a user was off the leaderboard
 * are gaps; buckets without any scrape are simply absent.
 */
export function HistoryChart({
    data,
    series,
    metric,
    from,
    to,
    className,
    legend = true,
}: {
    data: Record<string, string | number | null>[]
    series: HistorySeries[]
    metric: Metric
    from: string
    to: string
    className?: string
    legend?: boolean
}) {
    if (data.length === 0 || series.length === 0) {
        return <ChartEmpty>No scrapes in this range.</ChartEmpty>
    }
    const meta = METRIC_META[metric]
    const config: ChartConfig = Object.fromEntries(
        series.map((s) => [`u${s.uid}`, { label: s.label, color: s.color }])
    )
    const tick = timeTickFormat(from, to)

    return (
        <ChartContainer
            config={config}
            className={cn("aspect-auto h-80 w-full", className)}
        >
            <LineChart data={data} margin={{ left: 0, right: 8, top: 4 }}>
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
                    width={
                        metric === "avg_time_s"
                            ? 64
                            : metric === "rank"
                              ? 48
                              : 56
                    }
                    reversed={metric === "rank"}
                    domain={
                        // ranks start at #1, so never pad above it
                        metric === "rank"
                            ? [
                                  (min: number) => Math.max(1, min - 1),
                                  (max: number) => max + 1,
                              ]
                            : ["auto", "auto"]
                    }
                    padding={{ top: 8, bottom: 8 }}
                    // whole seconds, or close durations repeat as "2m 56s"
                    allowDecimals={metric !== "rank" && metric !== "avg_time_s"}
                    tickFormatter={(v: number) =>
                        metric === "rank" ||
                        metric === "avg_time_s" ||
                        metric === "acceptance_rate"
                            ? meta.format(v)
                            : compactTick.format(v)
                    }
                />
                <ChartTooltip
                    content={
                        <ChartTooltipContent
                            indicator="line"
                            labelFormatter={(_, p) =>
                                p?.[0]?.payload?.scrapedAt
                                    ? `${formatInstant(String(p[0].payload.scrapedAt), "MMM d, yyyy HH:mm")} ET`
                                    : ""
                            }
                            formatter={(value, name, item) => (
                                <div className="flex w-full items-center justify-between gap-4">
                                    <span className="flex items-center gap-1.5 text-muted-foreground">
                                        <span
                                            className="h-0.5 w-3 shrink-0"
                                            style={{ background: item.color }}
                                        />
                                        {config[String(name)]?.label}
                                    </span>
                                    <span className="font-mono font-medium text-foreground tabular-nums">
                                        {value === null || value === undefined
                                            ? "off board"
                                            : meta.format(Number(value))}
                                    </span>
                                </div>
                            )}
                        />
                    }
                />
                {series.map((s) => (
                    <Line
                        key={s.uid}
                        dataKey={`u${s.uid}`}
                        type={metric === "rank" ? "stepAfter" : "monotone"}
                        stroke={`var(--color-u${s.uid})`}
                        strokeWidth={2}
                        dot={data.length <= 2 ? { r: 4 } : false}
                        activeDot={{
                            r: 4,
                            strokeWidth: 2,
                            stroke: "var(--background)",
                        }}
                        connectNulls={false}
                        isAnimationActive={false}
                    />
                ))}
                {legend && series.length > 1 && (
                    <ChartLegend
                        itemSorter={null}
                        content={
                            <ChartLegendContent className="flex-wrap gap-y-1" />
                        }
                    />
                )}
            </LineChart>
        </ChartContainer>
    )
}
