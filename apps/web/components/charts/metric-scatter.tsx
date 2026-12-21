"use client"

import { CartesianGrid, Scatter, ScatterChart, XAxis, YAxis } from "recharts"

import {
    ChartContainer,
    ChartLegend,
    ChartLegendContent,
    ChartTooltip,
    type ChartConfig,
} from "@/components/ui/chart"
import { METRIC_META } from "@/lib/analytics/metrics"
import type { LeaderboardRow, Metric } from "@/lib/analytics/types"

import { ChartEmpty } from "./chart-card"
import { compact } from "./format"

// gutter in px between the plot edges and the outermost dots
const EDGE = 12

const config = {
    top: { label: "Top 10", color: "var(--series-2)" },
    rest: { label: "Everyone else", color: "var(--muted-foreground)" },
} satisfies ChartConfig

interface Point {
    username: string
    rank: number
    x: number
    y: number
}

/** One metric against another across the users of the snapshot. */
export function MetricScatter({
    rows,
    x,
    y,
}: {
    rows: LeaderboardRow[]
    x: Metric
    y: Metric
}) {
    const points: Point[] = rows.flatMap((r) =>
        r.values[x] !== null && r.values[y] !== null && r.values.rank !== null
            ? [
                  {
                      username: r.username,
                      rank: r.values.rank,
                      x: r.values[x]!,
                      y: r.values[y]!,
                  },
              ]
            : []
    )
    if (points.length === 0)
        return <ChartEmpty>No users in this snapshot.</ChartEmpty>

    const [mx, my] = [METRIC_META[x], METRIC_META[y]]
    const axisFmt = (m: Metric) => (v: number) =>
        // ranks start at 1, so the nice 0 tick gets no label
        m === "rank" && v < 1
            ? ""
            : m === "avg_time_s" || m === "acceptance_rate"
              ? METRIC_META[m].format(v)
              : compact.format(v)

    return (
        <ChartContainer config={config} className="aspect-auto h-72 w-full">
            <ScatterChart margin={{ left: 0, right: 8, bottom: 4 }}>
                <CartesianGrid />
                <XAxis
                    type="number"
                    dataKey="x"
                    name={mx.label}
                    tickMargin={8}
                    padding={{ left: EDGE, right: EDGE }}
                    reversed={x === "rank"}
                    tickFormatter={axisFmt(x)}
                />
                <YAxis
                    type="number"
                    dataKey="y"
                    name={my.label}
                    width={60}
                    padding={{ top: EDGE, bottom: EDGE }}
                    reversed={y === "rank"}
                    tickFormatter={axisFmt(y)}
                />
                <ChartTooltip
                    cursor={{ strokeDasharray: "3 3" }}
                    content={({ active, payload }) => {
                        const p = active
                            ? (payload?.[0]?.payload as Point | undefined)
                            : undefined
                        if (!p) return null
                        return (
                            <div className="grid min-w-36 gap-1 border bg-background px-2.5 py-1.5 text-xs shadow-xl">
                                <div className="font-medium">
                                    #{p.rank} {p.username}
                                </div>
                                <div className="flex justify-between gap-4 text-muted-foreground">
                                    {mx.short}
                                    <span className="font-mono text-foreground tabular-nums">
                                        {mx.format(p.x)}
                                    </span>
                                </div>
                                <div className="flex justify-between gap-4 text-muted-foreground">
                                    {my.short}
                                    <span className="font-mono text-foreground tabular-nums">
                                        {my.format(p.y)}
                                    </span>
                                </div>
                            </div>
                        )
                    }}
                />
                <Scatter
                    name="rest"
                    data={points.filter((p) => p.rank > 10)}
                    fill="var(--color-rest)"
                    fillOpacity={0.45}
                    isAnimationActive={false}
                />
                <Scatter
                    name="top"
                    data={points.filter((p) => p.rank <= 10)}
                    fill="var(--color-top)"
                    stroke="var(--background)"
                    strokeWidth={2}
                    isAnimationActive={false}
                />
                <ChartLegend
                    itemSorter={null}
                    content={<ChartLegendContent nameKey="name" />}
                />
            </ScatterChart>
        </ChartContainer>
    )
}
