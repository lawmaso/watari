import { TZDate } from "@date-fns/tz"
import { format } from "date-fns"

import type {
    Comparison,
    DateRange,
    LeaderboardContext,
    Period,
    RangePreset,
    RangeSpec,
    ScopedRange,
} from "./types"

/** The site's timezone: periods, ET days and SQL buckets all use it. */
export const SITE_TZ = "America/New_York"

const HOUR = 3_600_000
const DAY = 24 * HOUR
/** `resolve_bucket()` rejects longer ranges. */
export const MAX_SPAN_DAYS = 1000

const PERIOD_RE = /^(\d{4})-(\d{2})(?:-01)?$/
const DAY_RE = /^(\d{4})-(\d{2})-(\d{2})$/

const pad = (n: number) => String(n).padStart(2, "0")
const et = (d: Date) => new TZDate(d.getTime(), SITE_TZ)
const instant = (d: Date) => new Date(d.getTime())

/** Parses `YYYY-MM` or `YYYY-MM-01`. */
export function parsePeriod(s: string | null | undefined): Period | null {
    const m = s ? PERIOD_RE.exec(s) : null
    if (!m) return null
    const month = Number(m[2])
    if (month < 1 || month > 12) return null
    return `${m[1]}-${m[2]}-01` as Period
}

/** The ET month containing an instant. */
export function periodOf(d: Date): Period {
    const t = et(d)
    return `${t.getFullYear()}-${pad(t.getMonth() + 1)}-01` as Period
}

/** `YYYY-MM`, as used in URLs. */
export function periodSlug(p: Period): string {
    return p.slice(0, 7)
}

export function formatPeriod(p: Period, style: "long" | "short" = "long") {
    const [y, m] = p.split("-").map(Number)
    return format(
        new Date(y, m - 1, 1),
        style === "long" ? "MMMM yyyy" : "MMM yyyy"
    )
}

export function leaderboardTitle(lb: LeaderboardContext) {
    return lb.kind === "global"
        ? "Global leaderboard"
        : `${formatPeriod(lb.period)} leaderboard`
}

/** `[first of month 00:00 ET, first of next month 00:00 ET)`. */
export function periodBounds(p: Period): DateRange {
    const [y, m] = p.split("-").map(Number)
    return {
        from: instant(new TZDate(y, m - 1, 1, SITE_TZ)),
        to: instant(new TZDate(y, m, 1, SITE_TZ)),
    }
}

/** Start of an ET calendar day `YYYY-MM-DD`, offset by whole days. */
export function etDayStart(day: string, offsetDays = 0): Date | null {
    const m = DAY_RE.exec(day)
    if (!m) return null
    const [y, mo, d] = [Number(m[1]), Number(m[2]), Number(m[3])]
    const t = new TZDate(y, mo - 1, d + offsetDays, SITE_TZ)
    if (Number.isNaN(t.getTime())) return null
    return instant(t)
}

/** The ET calendar day containing an instant, `YYYY-MM-DD`. */
export function etDay(d: Date): string {
    const t = et(d)
    return `${t.getFullYear()}-${pad(t.getMonth() + 1)}-${pad(t.getDate())}`
}

export function isDay(s: string): boolean {
    return etDayStart(s) !== null
}

// ---------------------------------------------------------------------------
// Presets

export function presetsFor(lb: LeaderboardContext): RangePreset[] {
    return lb.kind === "monthly"
        ? ["24h", "7d", "period"]
        : ["24h", "7d", "30d", "90d", "all"]
}

export function defaultPreset(lb: LeaderboardContext): RangePreset {
    return lb.kind === "monthly" ? "period" : "30d"
}

export function presetLabel(p: RangePreset, lb: LeaderboardContext): string {
    switch (p) {
        case "24h":
            return "Last 24 hours"
        case "7d":
            return "Last 7 days"
        case "30d":
            return "Last 30 days"
        case "90d":
            return "Last 90 days"
        case "period":
            return lb.kind === "monthly" ? "Whole month" : "All time"
        case "all":
            return "All time"
    }
}

// ---------------------------------------------------------------------------
// Scoping

/**
 * The widest window a leaderboard allows, ending at its "now". A monthly
 * leaderboard is confined to its month (ending at its last instant for past
 * months); the global leaderboard to the last `MAX_SPAN_DAYS`.
 */
export function scopeBounds(lb: LeaderboardContext, now: Date): DateRange {
    if (lb.kind === "global") {
        return { from: new Date(now.getTime() - MAX_SPAN_DAYS * DAY), to: now }
    }
    const p = periodBounds(lb.period)
    const to = now < p.to ? now : p.to
    return { from: p.from, to: to > p.from ? to : p.to }
}

export interface ScopeOptions {
    now: Date
    /** Earliest data available, used by the "all" preset. */
    firstAt?: Date | null
}

/**
 * Resolves a range spec into a window that cannot leave the leaderboard's
 * scope. This is the only way to build a `ScopedRange`.
 */
export function scopeRange(
    lb: LeaderboardContext,
    spec: RangeSpec,
    { now, firstAt }: ScopeOptions
): ScopedRange {
    const scope = scopeBounds(lb, now)
    const end = scope.to
    const back = (ms: number) => ({
        from: new Date(end.getTime() - ms),
        to: end,
    })

    let r: DateRange
    if ("preset" in spec) {
        switch (spec.preset) {
            case "24h":
                r = back(DAY)
                break
            case "7d":
                r = back(7 * DAY)
                break
            case "30d":
                r = back(30 * DAY)
                break
            case "90d":
                r = back(90 * DAY)
                break
            case "period":
            case "all":
                r = { from: firstAt ?? scope.from, to: end }
                break
        }
    } else {
        const from = etDayStart(spec.fromDay)
        const to = etDayStart(spec.toDay, 1)
        r = from && to ? { from, to } : scope
    }

    let from = r.from > scope.from ? r.from : scope.from
    let to = r.to < scope.to ? r.to : scope.to
    if (from >= to) ({ from, to } = scope)

    return { from, to, leaderboard: lb, __scoped: true }
}

/** Maps a comparison onto `resolve_scrape_pair` arguments. */
export function comparisonArgs(
    compare: Comparison,
    window: ScopedRange
): { p_vs: string; p_vs_at?: string } {
    if (compare.vs === "range_start") {
        return { p_vs: "at", p_vs_at: window.from.toISOString() }
    }
    if (compare.vs === "at") {
        return { p_vs: "at", p_vs_at: compare.at.toISOString() }
    }
    return { p_vs: compare.vs }
}

export function comparisonLabel(c: Comparison, lb: LeaderboardContext): string {
    switch (c.vs) {
        case "last_change":
            return "Last change"
        case "previous":
            return "Previous scrape"
        case "24h":
            return "24 hours ago"
        case "1d":
            return "End of yesterday"
        case "7d":
            return "7 days ago"
        case "period_start":
            return lb.kind === "monthly" ? "Start of month" : "First scrape"
        case "range_start":
            return "Start of range"
        case "at":
            return `At ${formatInstant(c.at.toISOString())}`
    }
}

// ---------------------------------------------------------------------------
// Formatting (always in the site's timezone)

export function formatInstant(
    iso: string,
    pattern = "MMM d, yyyy HH:mm"
): string {
    return format(et(new Date(iso)), pattern)
}

export function formatRange(r: DateRange): string {
    const sameYear = et(r.from).getFullYear() === et(r.to).getFullYear()
    const pattern = sameYear ? "MMM d, HH:mm" : "MMM d, yyyy HH:mm"
    return `${format(et(r.from), pattern)} – ${format(et(r.to), pattern)} ET`
}
