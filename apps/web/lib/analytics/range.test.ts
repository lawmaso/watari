import { describe, expect, it } from "vitest"

import { parseAnalyticsQuery, parseComparison, parseRangeSpec } from "./params"
import {
    comparisonArgs,
    etDay,
    etDayStart,
    parsePeriod,
    periodBounds,
    periodOf,
    scopeRange,
} from "./range"
import type { LeaderboardContext, Period } from "./types"

const nov = { kind: "monthly", period: "2026-11-01" as Period } as const
const global: LeaderboardContext = { kind: "global" }
const iso = (d: Date) => d.toISOString()

describe("periods", () => {
    it("parses month slugs", () => {
        expect(parsePeriod("2026-11")).toBe("2026-11-01")
        expect(parsePeriod("2026-11-01")).toBe("2026-11-01")
        expect(parsePeriod("2026-13")).toBeNull()
        expect(parsePeriod("2026-11-02")).toBeNull()
    })

    it("bounds months in ET across DST", () => {
        // EDT ends Nov 1 2026: Nov starts at UTC-4, Dec at UTC-5
        const b = periodBounds(nov.period)
        expect(iso(b.from)).toBe("2026-11-01T04:00:00.000Z")
        expect(iso(b.to)).toBe("2026-12-01T05:00:00.000Z")
    })

    it("assigns instants to ET months", () => {
        expect(periodOf(new Date("2026-12-01T03:00:00Z"))).toBe("2026-11-01")
        expect(periodOf(new Date("2026-12-01T05:00:00Z"))).toBe("2026-12-01")
    })

    it("handles ET days", () => {
        expect(iso(etDayStart("2026-03-08")!)).toBe("2026-03-08T05:00:00.000Z")
        expect(iso(etDayStart("2026-03-08", 1)!)).toBe(
            "2026-03-09T04:00:00.000Z"
        )
        expect(etDay(new Date("2026-03-09T03:59:00Z"))).toBe("2026-03-08")
        expect(etDayStart("2026-02-30x")).toBeNull()
    })
})

describe("scopeRange", () => {
    const now = new Date("2026-12-09T15:00:00Z")

    it("confines a past month to its own bounds", () => {
        const r = scopeRange(nov, { preset: "period" }, { now })
        expect(r).toMatchObject(periodBounds(nov.period))
        const day = scopeRange(nov, { preset: "24h" }, { now })
        expect(iso(day.to)).toBe("2026-12-01T05:00:00.000Z")
        expect(iso(day.from)).toBe("2026-11-30T05:00:00.000Z")
    })

    it("clamps custom ranges to the month", () => {
        const r = scopeRange(
            nov,
            { fromDay: "2026-10-20", toDay: "2026-11-03" },
            { now }
        )
        expect(iso(r.from)).toBe("2026-11-01T04:00:00.000Z")
        expect(iso(r.to)).toBe("2026-11-04T05:00:00.000Z")
    })

    it("falls back to the whole scope when a range misses it", () => {
        const r = scopeRange(
            nov,
            { fromDay: "2026-09-01", toDay: "2026-09-10" },
            { now }
        )
        expect(r).toMatchObject(periodBounds(nov.period))
    })

    it("ends the current month at now", () => {
        const dec = { kind: "monthly", period: "2026-12-01" as Period } as const
        const r = scopeRange(dec, { preset: "period" }, { now })
        expect(r.to).toEqual(now)
    })

    it("keeps a future month non-empty", () => {
        const jan = { kind: "monthly", period: "2027-01-01" as Period } as const
        const r = scopeRange(jan, { preset: "period" }, { now })
        expect(r.from < r.to).toBe(true)
    })

    it("starts global 'all' at the first scrape", () => {
        const firstAt = new Date("2026-10-19T00:00:00Z")
        const r = scopeRange(global, { preset: "all" }, { now, firstAt })
        expect(r.from).toEqual(firstAt)
        expect(r.to).toEqual(now)
    })
})

describe("params", () => {
    it("rejects presets invalid for the leaderboard", () => {
        expect(parseRangeSpec("90d", nov)).toEqual({ preset: "period" })
        expect(parseRangeSpec("90d", global)).toEqual({ preset: "90d" })
        expect(parseRangeSpec("2026-11-09..2026-11-02", nov)).toEqual({
            fromDay: "2026-11-02",
            toDay: "2026-11-09",
        })
    })

    it("parses comparisons", () => {
        expect(parseComparison("7d")).toEqual({ vs: "7d" })
        expect(parseComparison("nope")).toEqual({ vs: "last_change" })
        const at = parseComparison("at:2026-11-05")
        expect(at.vs === "at" && iso(at.at)).toBe("2026-11-05T05:00:00.000Z")
    })

    it("maps range_start onto the scoped window", () => {
        const now = new Date("2026-12-09T15:00:00Z")
        const q = parseAnalyticsQuery(
            nov,
            { range: "2026-11-10..2026-11-20", vs: "range_start" },
            { now }
        )
        expect(comparisonArgs(q.compare, q.window)).toEqual({
            p_vs: "at",
            p_vs_at: "2026-11-10T05:00:00.000Z",
        })
        expect(q.metric).toBe("total_points")
    })
})
