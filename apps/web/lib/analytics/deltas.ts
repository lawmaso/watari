import { METRIC_META } from "./metrics"
import {
    METRICS,
    type Delta,
    type DiffRow,
    type LeaderboardRow,
    type Metric,
    type MetricValues,
    type ResolvedPair,
} from "./types"

const EPSILON = 1e-9

export function computeDelta(
    metric: Metric,
    curr: number | null,
    prev: number | null,
    hasBaseline: boolean
): Delta {
    if (!hasBaseline) return { kind: "no_baseline" }
    if (curr === null) return { kind: "dropped" }
    if (prev === null) return { kind: "new" }

    const abs = curr - prev
    const pct = Math.abs(prev) < EPSILON ? null : (abs / Math.abs(prev)) * 100
    const up = METRIC_META[metric].better === "higher"
    const trend =
        Math.abs(abs) < EPSILON ? "flat" : abs > 0 === up ? "better" : "worse"
    return { kind: "value", abs, pct, trend }
}

/**
 * Sort key of a delta: the measured change, or `undefined` for new, dropped
 * and missing baselines so tables can keep them last in either direction.
 */
export function deltaSortKey(d: Delta): number | undefined {
    return d.kind === "value" ? d.abs : undefined
}

function values(row: DiffRow, prefix: "" | "prev_"): MetricValues {
    return Object.fromEntries(
        METRICS.map((m) => [m, row[`${prefix}${m}`] ?? null])
    ) as MetricValues
}

export function toLeaderboardRows(
    diff: DiffRow[],
    pair: ResolvedPair
): LeaderboardRow[] {
    const hasBaseline = pair.prevId !== null
    return diff.map((row) => {
        const curr = values(row, "")
        const prev = values(row, "prev_")
        const deltas = Object.fromEntries(
            METRICS.map((m) => [
                m,
                computeDelta(m, curr[m], prev[m], hasBaseline),
            ])
        ) as Record<Metric, Delta>
        return {
            uid: row.uid,
            username: row.username,
            memberSince: row.member_since,
            // without a baseline every row would read "new"
            status: hasBaseline ? row.status : "same",
            values: curr,
            prev,
            deltas,
            lastActive: row.last_active ?? row.prev_last_active,
        }
    })
}
