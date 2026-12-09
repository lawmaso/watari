import type { Database } from "@/lib/database.types"

export type LeaderboardKind = Database["public"]["Enums"]["leaderboard"]

/** First day of an ET calendar month, `YYYY-MM-01`. Minted only by `parsePeriod`/`periodOf`. */
export type Period = string & { readonly __brand: "Period" }

/**
 * Which leaderboard a query is about. A monthly leaderboard always carries
 * its period, so every query and comparison is scoped to that month.
 */
export type LeaderboardContext =
    { kind: "global" } | { kind: "monthly"; period: Period }

/** Must mirror `assert_metric()` in the read API. */
export const METRICS = [
    "rank",
    "total_points",
    "solved",
    "attempted",
    "acceptance_rate",
    "avg_time_s",
    "avg_points",
] as const
export type Metric = (typeof METRICS)[number]

/** Half-open `[from, to)` interval of instants. */
export interface DateRange {
    from: Date
    to: Date
}

/** A range clamped to a leaderboard's scope. Minted only by `scopeRange`. */
export type ScopedRange = DateRange & {
    readonly leaderboard: LeaderboardContext
    readonly __scoped: true
}

export const RANGE_PRESETS = [
    "24h",
    "7d",
    "30d",
    "90d",
    "period",
    "all",
] as const
export type RangePreset = (typeof RANGE_PRESETS)[number]

/** A preset, or ET calendar days `from`..`to`, both inclusive (`YYYY-MM-DD`). */
export type RangeSpec =
    { preset: RangePreset } | { fromDay: string; toDay: string }

export const COMPARISON_MODES = [
    "last_change",
    "previous",
    "24h",
    "1d",
    "7d",
    "period_start",
    "range_start",
] as const
export type ComparisonMode = (typeof COMPARISON_MODES)[number]

/** What deltas and "then" distributions are measured against. */
export type Comparison = { vs: ComparisonMode } | { vs: "at"; at: Date }

export const BUCKETS = ["hour", "day", "week"] as const
export type Bucket = (typeof BUCKETS)[number]

/** Everything an analytics page needs, parsed once from the URL. */
export interface AnalyticsQuery {
    leaderboard: LeaderboardContext
    /** Metrics/series are computed over this window; `window.to` is the "as of" instant. */
    window: ScopedRange
    rangeSpec: RangeSpec
    compare: Comparison
    metric: Metric
    bucket: Bucket | null
}

// ---------------------------------------------------------------------------
// Read API results, with the nullability the generated types cannot express.
// Timestamps stay ISO strings so results can cross the server/client boundary.

export interface PeriodInfo {
    kind: LeaderboardKind
    period: Period | null
    firstAt: string
    lastAt: string
    scrapes: number
}

export interface ResolvedPair {
    currId: number
    currAt: string
    period: Period | null
    prevId: number | null
    prevAt: string | null
    /** The requested baseline did not exist; the earliest scrape in scope was used. */
    fallback: boolean
}

export type MetricValues = Record<Metric, number | null>

export interface DiffRow {
    uid: number
    username: string
    member_since: string | null
    status: "new" | "dropped" | "same"
    rank: number | null
    prev_rank: number | null
    total_points: number | null
    prev_total_points: number | null
    solved: number | null
    prev_solved: number | null
    attempted: number | null
    prev_attempted: number | null
    acceptance_rate: number | null
    prev_acceptance_rate: number | null
    avg_time_s: number | null
    prev_avg_time_s: number | null
    avg_points: number | null
    prev_avg_points: number | null
    last_active: string | null
    prev_last_active: string | null
}

export type Delta =
    /** The comparison has no baseline scrape at all. */
    | { kind: "no_baseline" }
    /** The user is absent from the baseline. */
    | { kind: "new" }
    /** The user is absent now. */
    | { kind: "dropped" }
    | {
          kind: "value"
          abs: number
          /** `null` when the baseline is 0. */
          pct: number | null
          trend: "better" | "worse" | "flat"
      }

export interface LeaderboardRow {
    uid: number
    username: string
    memberSince: string | null
    status: "new" | "dropped" | "same"
    values: MetricValues
    prev: MetricValues
    deltas: Record<Metric, Delta>
    lastActive: string | null
}

export interface LeaderboardSnapshot {
    pair: ResolvedPair
    rows: LeaderboardRow[]
}

export interface HistogramBin {
    bin: number
    lo: number
    hi: number
    now: number
    then: number
}

export interface SummaryStats {
    n: number
    mean: number
    stddev: number | null
    min: number
    p10: number
    p25: number
    median: number
    p75: number
    p90: number
    max: number
}

export interface Distribution {
    pair: ResolvedPair
    histogram: HistogramBin[]
    now: SummaryStats | null
    then: SummaryStats | null
}

export interface SeriesPoint {
    bucket: string
    scrapeId: number
    scrapedAt: string
    players: number
    mean: number
    min: number
    p10: number
    p25: number
    median: number
    p75: number
    p90: number
    max: number
    top1: number | null
    top10: number | null
    top25: number | null
    top50: number | null
}

export interface HistoryPoint {
    bucket: string
    scrapeId: number
    scrapedAt: string
    uid: number
    /** False when the user was not on the leaderboard in this bucket's scrape. */
    present: boolean
    leaderboardSize: number
    values: MetricValues
}

export interface UserProfile {
    uid: number
    username: string
    memberSince: string | null
    firstSeen: string | null
    lastSeen: string | null
    monthlyScrapes: number
    globalScrapes: number
}
