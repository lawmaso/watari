import type { Metric } from "./types"

export interface MetricMeta {
    label: string
    short: string
    type: string
    description: string
    better: "higher" | "lower"
    /** Formats a value of the metric. */
    format: (v: number) => string
    /** Formats a difference between two values of the metric. */
    formatDelta: (v: number) => string
}

const int = new Intl.NumberFormat("en-US", { maximumFractionDigits: 0 })
const dec = new Intl.NumberFormat("en-US", {
    minimumFractionDigits: 0,
    maximumFractionDigits: 2,
})

const signed = (f: (v: number) => string) => (v: number) =>
    `${v > 0 ? "+" : v < 0 ? "−" : "±"}${f(Math.abs(v))}`

export function formatDuration(seconds: number): string {
    const abs = Math.abs(seconds)
    if (abs < 10) return `${dec.format(Math.round(abs * 10) / 10)}s`
    const s = Math.round(abs)
    const h = Math.floor(s / 3600)
    const m = Math.floor((s % 3600) / 60)
    const r = s % 60
    if (h > 0) return `${h}h ${m}m`
    if (m > 0) return `${m}m ${r}s`
    return `${r}s`
}

const integer = { format: int.format, formatDelta: signed(int.format) }
const decimal = { format: dec.format, formatDelta: signed(dec.format) }

export const METRIC_META: Record<Metric, MetricMeta> = {
    rank: {
        label: "Rank",
        short: "Rank",
        type: "pos",
        description: "Position on the leaderboard",
        better: "lower",
        format: (v) => `#${int.format(v)}`,
        formatDelta: signed(int.format),
    },
    total_points: {
        label: "Total points",
        short: "Points",
        type: "pts",
        description: "Points earned",
        better: "higher",
        ...integer,
    },
    solved: {
        label: "Solved",
        short: "Solved",
        type: "solved",
        description: "Problems solved",
        better: "higher",
        ...integer,
    },
    attempted: {
        label: "Attempted",
        short: "Attempted",
        type: "attempted",
        description: "Problems attempted",
        better: "higher",
        ...integer,
    },
    acceptance_rate: {
        label: "Acceptance rate",
        short: "Accept %",
        type: "percent",
        description: "Solved as a share of attempted",
        better: "higher",
        format: (v) => `${dec.format(v)}%`,
        formatDelta: (v) => `${signed(dec.format)(v)} pp`,
    },
    avg_time_s: {
        label: "Average time",
        short: "Avg time",
        type: "s",
        description: "Average time to solve",
        better: "lower",
        format: formatDuration,
        formatDelta: signed(formatDuration),
    },
    avg_points: {
        label: "Average points",
        short: "Avg pts",
        type: "pts",
        description: "Points per solved problem",
        better: "higher",
        ...decimal,
    },
}
