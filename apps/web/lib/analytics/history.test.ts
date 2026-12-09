import { describe, expect, it } from "vitest"

import { pivotHistory, summarizeMovement } from "./history"
import type { HistoryPoint, MetricValues } from "./types"

const values = (rank: number | null, pts: number | null): MetricValues => ({
    rank,
    total_points: pts,
    solved: null,
    attempted: null,
    acceptance_rate: null,
    avg_time_s: null,
    avg_points: null,
})

const pt = (
    bucket: string,
    uid: number,
    rank: number | null,
    pts: number | null
): HistoryPoint => ({
    bucket,
    scrapeId: 1,
    scrapedAt: bucket,
    uid,
    present: rank !== null,
    leaderboardSize: 100,
    values: values(rank, pts),
})

const points = [
    pt("a", 1, 5, 100),
    pt("a", 2, null, null),
    pt("b", 1, 3, 150),
    pt("b", 2, 9, 40),
    pt("c", 1, 4, 170),
    pt("c", 2, 7, 60),
]

describe("pivotHistory", () => {
    it("gives one row per bucket with gaps for absent users", () => {
        const rows = pivotHistory(points, "rank")
        expect(rows).toHaveLength(3)
        expect(rows[0]).toMatchObject({ bucket: "a", u1: 5, u2: null })
    })
})

describe("summarizeMovement", () => {
    it("tracks first, last, best and presence", () => {
        const [a, b] = summarizeMovement(points, [1, 2], "total_points")
        expect(a).toMatchObject({
            first: 5,
            last: 4,
            best: 3,
            worst: 5,
            present: 3,
            metricFirst: 100,
            metricLast: 170,
        })
        expect(b).toMatchObject({ first: 9, last: 7, present: 2, buckets: 3 })
    })
})
