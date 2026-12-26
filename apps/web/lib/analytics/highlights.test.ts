import { describe, expect, it } from "vitest"

import { toLeaderboardRows } from "./deltas"
import {
    biggestDrop,
    closingIn,
    highestEntry,
    highestExit,
    smallestGap,
    topMover,
} from "./highlights"
import type { DiffRow } from "./types"

/** `[rank, points, avg time]` now and in the baseline; `null` when absent. */
type Side = [number, number, number] | null

function rows(users: Record<string, [now: Side, prev: Side]>, prevId = 1) {
    const diff = Object.entries(users).map(
        ([username, [now, prev]], i): DiffRow => ({
            uid: i,
            username,
            member_since: null,
            status: !prev ? "new" : !now ? "dropped" : "same",
            rank: now?.[0] ?? null,
            prev_rank: prev?.[0] ?? null,
            total_points: now?.[1] ?? null,
            prev_total_points: prev?.[1] ?? null,
            avg_time_s: now?.[2] ?? null,
            prev_avg_time_s: prev?.[2] ?? null,
            solved: null,
            prev_solved: null,
            attempted: null,
            prev_attempted: null,
            acceptance_rate: null,
            prev_acceptance_rate: null,
            avg_points: null,
            prev_avg_points: null,
            last_active: null,
            prev_last_active: null,
        })
    )
    return toLeaderboardRows(diff, {
        currId: 2,
        currAt: "2026-01-02T00:00:00Z",
        period: null,
        prevId: prevId || null,
        prevAt: null,
        fallback: false,
    })
}

const board = rows({
    ann: [
        [1, 1000, 60],
        [1, 900, 50],
    ],
    bob: [
        [2, 900, 40],
        [4, 500, 70],
    ],
    cat: [
        [3, 880, 30],
        [2, 880, 30],
    ],
    dan: [[4, 500, 30], null],
    eve: [[5, 100, 30], null],
    fay: [null, [3, 600, 30]],
    gus: [null, [5, 100, 30]],
})

describe("movers", () => {
    it("picks the largest improvement in the metric's direction", () => {
        expect(topMover(board, "rank")?.username).toBe("bob")
        expect(topMover(board, "total_points")?.username).toBe("bob")
        expect(topMover(board, "avg_time_s")?.username).toBe("bob")
        expect(biggestDrop(board)?.username).toBe("cat")
    })

    it("is empty when nobody improved or there is no baseline", () => {
        const still = rows({
            ann: [
                [1, 10, 60],
                [1, 10, 50],
            ],
        })
        expect(topMover(still, "total_points")).toBeNull()
        expect(topMover(still, "avg_time_s")).toBeNull()
        const noBaseline = rows({ ann: [[1, 10, 60], null] }, 0)
        expect(topMover(noBaseline, "total_points")).toBeNull()
        expect(highestEntry(noBaseline)).toBeNull()
    })
})

describe("entries and exits", () => {
    it("picks the best rank on each side", () => {
        expect(highestEntry(board)?.username).toBe("dan")
        expect(highestExit(board)?.username).toBe("fay")
    })
})

describe("chases", () => {
    it("finds the tightest gap between neighbours", () => {
        expect(smallestGap(board)).toMatchObject({
            chaser: { username: "cat" },
            target: { username: "bob" },
            gap: 20,
        })
    })

    it("finds the chaser who closed the largest share of their gap", () => {
        expect(closingIn(board)).toMatchObject({
            chaser: { username: "bob" },
            target: { username: "ann" },
            gap: 100,
            prevGap: 400,
        })
    })

    it("ignores ties and gaps that grew", () => {
        const tied = rows({
            ann: [
                [1, 10, 1],
                [1, 10, 1],
            ],
            bob: [
                [1, 10, 1],
                [2, 5, 1],
            ],
        })
        expect(smallestGap(tied)).toBeNull()
        const growing = rows({
            ann: [
                [1, 100, 1],
                [1, 50, 1],
            ],
            bob: [
                [2, 45, 1],
                [2, 40, 1],
            ],
        })
        expect(closingIn(growing)).toBeNull()
    })
})
