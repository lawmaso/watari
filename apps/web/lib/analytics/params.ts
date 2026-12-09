import {
    defaultPreset,
    etDayStart,
    isDay,
    parsePeriod,
    periodSlug,
    presetsFor,
    scopeRange,
    type ScopeOptions,
} from "./range"
import {
    BUCKETS,
    COMPARISON_MODES,
    METRICS,
    type AnalyticsQuery,
    type Bucket,
    type Comparison,
    type ComparisonMode,
    type LeaderboardContext,
    type Metric,
    type RangePreset,
    type RangeSpec,
} from "./types"

/**
 * URL search parameters shared by every analytics page. The URL is the single
 * source of truth for analytics state; values are validated here only.
 */
export const PARAM = {
    range: "range",
    vs: "vs",
    metric: "metric",
    bucket: "bucket",
    uids: "uids",
    x: "x",
    y: "y",
} as const

export type SearchParams = Record<string, string | string[] | undefined>

export const DEFAULT_METRIC: Metric = "total_points"
export const DEFAULT_COMPARISON: Comparison = { vs: "last_change" }
/** One line per categorical series slot. */
export const MAX_HISTORY_USERS = 8

const first = (v: string | string[] | undefined | null) =>
    (Array.isArray(v) ? v[0] : v) ?? null

const includes = <T extends string>(list: readonly T[], v: unknown): v is T =>
    list.includes(v as T)

// ---------------------------------------------------------------------------
// Leaderboard slug: "global" or "YYYY-MM"

export function parseLeaderboardSlug(slug: string): LeaderboardContext | null {
    if (slug === "global") return { kind: "global" }
    const period = /^\d{4}-\d{2}$/.test(slug) ? parsePeriod(slug) : null
    return period ? { kind: "monthly", period } : null
}

export function leaderboardSlug(lb: LeaderboardContext): string {
    return lb.kind === "global" ? "global" : periodSlug(lb.period)
}

export function sameLeaderboard(a: LeaderboardContext, b: LeaderboardContext) {
    return leaderboardSlug(a) === leaderboardSlug(b)
}

// ---------------------------------------------------------------------------
// Individual parameters

/** A preset valid for the leaderboard, or `YYYY-MM-DD..YYYY-MM-DD` ET days. */
export function parseRangeSpec(
    raw: string | null,
    lb: LeaderboardContext
): RangeSpec {
    if (raw && includes(presetsFor(lb), raw)) return { preset: raw }
    const [fromDay, toDay] = raw?.split("..") ?? []
    if (fromDay && toDay && isDay(fromDay) && isDay(toDay)) {
        return fromDay <= toDay
            ? { fromDay, toDay }
            : { fromDay: toDay, toDay: fromDay }
    }
    return { preset: defaultPreset(lb) }
}

export function serializeRangeSpec(spec: RangeSpec): string {
    return "preset" in spec ? spec.preset : `${spec.fromDay}..${spec.toDay}`
}

export function isPreset(spec: RangeSpec, p: RangePreset) {
    return "preset" in spec && spec.preset === p
}

/** A comparison mode, or `at:<YYYY-MM-DD | ISO instant>`. */
export function parseComparison(raw: string | null): Comparison {
    if (includes(COMPARISON_MODES, raw)) return { vs: raw }
    if (raw?.startsWith("at:")) {
        const v = raw.slice(3)
        const at = isDay(v) ? etDayStart(v) : new Date(v)
        if (at && !Number.isNaN(at.getTime())) return { vs: "at", at }
    }
    return DEFAULT_COMPARISON
}

export function serializeComparison(c: Comparison): string {
    return c.vs === "at" ? `at:${c.at.toISOString()}` : c.vs
}

export function comparisonMode(c: Comparison): ComparisonMode | "at" {
    return c.vs
}

export function parseMetric(raw: string | null, fallback = DEFAULT_METRIC) {
    return includes(METRICS, raw) ? raw : fallback
}

export function parseBucket(raw: string | null): Bucket | null {
    return includes(BUCKETS, raw) ? raw : null
}

/** Distinct positive uids, at most `MAX_HISTORY_USERS`. */
export function parseUids(raw: string | null): number[] {
    if (!raw) return []
    const uids = raw
        .split(",")
        .map((s) => Number(s.trim()))
        .filter((n) => Number.isInteger(n) && n > 0)
    return [...new Set(uids)].slice(0, MAX_HISTORY_USERS)
}

// ---------------------------------------------------------------------------
// Whole query

export function parseAnalyticsQuery(
    lb: LeaderboardContext,
    sp: SearchParams,
    opts: ScopeOptions
): AnalyticsQuery {
    const rangeSpec = parseRangeSpec(first(sp[PARAM.range]), lb)
    return {
        leaderboard: lb,
        rangeSpec,
        window: scopeRange(lb, rangeSpec, opts),
        compare: parseComparison(first(sp[PARAM.vs])),
        metric: parseMetric(first(sp[PARAM.metric])),
        bucket: parseBucket(first(sp[PARAM.bucket])),
    }
}

export function readParam(sp: SearchParams, key: string): string | null {
    return first(sp[key])
}

/** Applies a patch to search params; `null` removes a key. */
export function patchSearchParams(
    current: URLSearchParams | string,
    patch: Record<string, string | null | undefined>
): string {
    const next = new URLSearchParams(current)
    for (const [k, v] of Object.entries(patch)) {
        if (v === null) next.delete(k)
        else if (v !== undefined) next.set(k, v)
    }
    const s = next.toString()
    return s ? `?${s}` : ""
}
