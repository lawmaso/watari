import type { HistoryPoint, Metric } from "./types"

export interface HistorySeries {
    uid: number
    label: string
    /** CSS color of the series' categorical slot. */
    color: string
}

/** One row per bucket with a `u<uid>` column per user; absent users are null (a gap). */
export function pivotHistory(points: HistoryPoint[], metric: Metric) {
    const byBucket = new Map<string, Record<string, string | number | null>>()
    for (const p of points) {
        const row = byBucket.get(p.bucket) ?? {
            bucket: p.bucket,
            scrapedAt: p.scrapedAt,
            size: p.leaderboardSize,
        }
        row[`u${p.uid}`] = p.present ? p.values[metric] : null
        byBucket.set(p.bucket, row)
    }
    return [...byBucket.values()]
}

export interface Movement {
    uid: number
    first: number | null
    last: number | null
    best: number | null
    worst: number | null
    present: number
    buckets: number
    metricFirst: number | null
    metricLast: number | null
}

/** Rank movement and metric change per user across the window. */
export function summarizeMovement(
    points: HistoryPoint[],
    uids: number[],
    metric: Metric
): Movement[] {
    return uids.map((uid) => {
        const mine = points.filter((p) => p.uid === uid)
        const seen = mine.filter((p) => p.present)
        const ranks = seen
            .map((p) => p.values.rank)
            .filter((r): r is number => r !== null)
        const values = seen
            .map((p) => p.values[metric])
            .filter((v): v is number => v !== null)
        return {
            uid,
            first: ranks[0] ?? null,
            last: ranks.at(-1) ?? null,
            best: ranks.length ? Math.min(...ranks) : null,
            worst: ranks.length ? Math.max(...ranks) : null,
            present: seen.length,
            buckets: mine.length,
            metricFirst: values[0] ?? null,
            metricLast: values.at(-1) ?? null,
        }
    })
}

export const seriesColor = (slot: number) => `var(--series-${(slot % 8) + 1})`
