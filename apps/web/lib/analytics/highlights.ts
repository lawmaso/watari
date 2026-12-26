import { METRIC_META } from "./metrics"
import type { LeaderboardRow, Metric } from "./types"

/** The change in a metric, or `null` if the user is missing from either side. */
function change(row: LeaderboardRow, metric: Metric): number | null {
    const d = row.deltas[metric]
    return d.kind === "value" ? d.abs : null
}

/** The row with the highest positive score. The first row wins ties. */
function best(
    rows: LeaderboardRow[],
    score: (row: LeaderboardRow) => number | null
): LeaderboardRow | null {
    let top: LeaderboardRow | null = null
    let topScore = 0
    for (const row of rows) {
        const s = score(row)
        if (s !== null && s > topScore) {
            top = row
            topScore = s
        }
    }
    return top
}

/** The user who improved the most in a metric, if anyone did. */
export function topMover(rows: LeaderboardRow[], metric: Metric) {
    const sign = METRIC_META[metric].better === "higher" ? 1 : -1
    return best(rows, (r) => {
        const d = change(r, metric)
        return d === null ? null : d * sign
    })
}

/** The user who lost the most places while staying on the leaderboard. */
export function biggestDrop(rows: LeaderboardRow[]) {
    return best(rows, (r) => change(r, "rank"))
}

/** The best-ranked user who was not on the leaderboard before. */
export function highestEntry(rows: LeaderboardRow[]) {
    return best(rows, (r) =>
        r.status === "new" && r.values.rank !== null ? 1 / r.values.rank : null
    )
}

/** The user who held the best rank before leaving the leaderboard. */
export function highestExit(rows: LeaderboardRow[]) {
    return best(rows, (r) =>
        r.status === "dropped" && r.prev.rank !== null ? 1 / r.prev.rank : null
    )
}

export interface Chase {
    chaser: LeaderboardRow
    /** The user directly above the chaser. */
    target: LeaderboardRow
    /** Points between them now. */
    gap: number
    /** Points between them in the baseline, `null` if either was absent. */
    prevGap: number | null
}

/** Every pair of neighbours on the leaderboard that is separated by points. */
function chases(rows: LeaderboardRow[]): Chase[] {
    const ranked = rows
        .filter((r) => r.values.rank !== null && r.values.total_points !== null)
        .sort((a, b) => a.values.rank! - b.values.rank!)
    return ranked.slice(1).flatMap((chaser, i) => {
        const target = ranked[i]
        const gap = target.values.total_points! - chaser.values.total_points!
        if (gap <= 0) return []
        const gained = change(chaser, "total_points")
        const targetGained = change(target, "total_points")
        const prevGap =
            gained === null || targetGained === null
                ? null
                : gap + gained - targetGained
        return [{ chaser, target, gap, prevGap }]
    })
}

/** The neighbours with the fewest points between them. */
export function smallestGap(rows: LeaderboardRow[]): Chase | null {
    return chases(rows).reduce<Chase | null>(
        (min, c) => (min === null || c.gap < min.gap ? c : min),
        null
    )
}

/**
 * The chaser who would overtake soonest if both users kept their pace, i.e.
 * the one who closed the largest share of the gap they started with.
 */
export function closingIn(rows: LeaderboardRow[]): Chase | null {
    let top: Chase | null = null
    let topShare = 0
    for (const c of chases(rows)) {
        if (c.prevGap === null || c.prevGap <= c.gap) continue
        const share = 1 - c.gap / c.prevGap
        if (share > topShare) {
            top = c
            topShare = share
        }
    }
    return top
}
