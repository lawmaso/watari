import { describe, expect, it } from "vitest"

import { computeDelta, deltaSortKey, toLeaderboardRows } from "./deltas"
import type { DiffRow, ResolvedPair } from "./types"

describe("computeDelta", () => {
    it("measures absolute and percentage change", () => {
        expect(computeDelta("total_points", 150, 100, true)).toEqual({
            kind: "value",
            abs: 50,
            pct: 50,
            trend: "better",
        })
    })

    it("treats lower as better for rank and time", () => {
        expect(computeDelta("rank", 3, 5, true)).toMatchObject({
            abs: -2,
            trend: "better",
        })
        expect(computeDelta("avg_time_s", 90, 60, true)).toMatchObject({
            trend: "worse",
        })
    })

    it("has no percentage against a zero baseline", () => {
        expect(computeDelta("solved", 4, 0, true)).toMatchObject({
            abs: 4,
            pct: null,
        })
        expect(computeDelta("solved", 0, 0, true)).toMatchObject({
            trend: "flat",
            pct: null,
        })
    })

    it("distinguishes new, dropped and missing baselines", () => {
        expect(computeDelta("solved", 4, null, true)).toEqual({ kind: "new" })
        expect(computeDelta("solved", null, 4, true)).toEqual({
            kind: "dropped",
        })
        expect(computeDelta("solved", 4, 4, false)).toEqual({
            kind: "no_baseline",
        })
        expect(deltaSortKey({ kind: "new" })).toBeUndefined()
    })
})

describe("toLeaderboardRows", () => {
    const row = (over: Partial<DiffRow>): DiffRow => ({
        uid: 1,
        username: "alice",
        member_since: null,
        status: "same",
        rank: 1,
        prev_rank: 2,
        total_points: 10,
        prev_total_points: 5,
        solved: 1,
        prev_solved: 1,
        attempted: 1,
        prev_attempted: 1,
        acceptance_rate: 100,
        prev_acceptance_rate: 100,
        avg_time_s: 10,
        prev_avg_time_s: 10,
        avg_points: 10,
        prev_avg_points: 5,
        last_active: null,
        prev_last_active: null,
        ...over,
    })
    const pair: ResolvedPair = {
        currId: 2,
        currAt: "",
        period: null,
        prevId: 1,
        prevAt: "",
        fallback: false,
    }

    it("builds values and deltas per metric", () => {
        const [r] = toLeaderboardRows([row({})], pair)
        expect(r.values.rank).toBe(1)
        expect(r.deltas.rank).toMatchObject({ abs: -1, trend: "better" })
        expect(r.deltas.total_points).toMatchObject({ abs: 5, pct: 100 })
    })

    it("does not mark everyone new without a baseline", () => {
        const [r] = toLeaderboardRows([row({ status: "new" })], {
            ...pair,
            prevId: null,
        })
        expect(r.status).toBe("same")
        expect(r.deltas.solved).toEqual({ kind: "no_baseline" })
    })
})

describe("formatDuration", () => {
    it("keeps sub-second precision for small values", async () => {
        const { formatDuration } = await import("./metrics")
        expect(formatDuration(0.34)).toBe("0.3s")
        expect(formatDuration(75)).toBe("1m 15s")
        expect(formatDuration(3725)).toBe("1h 2m")
    })
})
