import "server-only"

import { cache } from "react"

import { createServerClient } from "@/lib/supabase/server"

import { toLeaderboardRows } from "./deltas"
import { comparisonArgs, parsePeriod } from "./range"
import type {
    AnalyticsQuery,
    DiffRow,
    Distribution,
    HistogramBin,
    HistoryPoint,
    LeaderboardContext,
    LeaderboardSnapshot,
    MetricValues,
    PeriodInfo,
    ResolvedPair,
    SeriesPoint,
    SummaryStats,
    UserProfile,
} from "./types"

/** A Data API failure; `code` is the PostgREST/SQLSTATE code (22023 = bad input). */
export class AnalyticsError extends Error {
    constructor(
        message: string,
        readonly code?: string
    ) {
        super(message)
        this.name = "AnalyticsError"
    }
}

function unwrap<T>({
    data,
    error,
}: {
    data: T | null
    error: { message: string; code?: string } | null
}): T {
    if (error) throw new AnalyticsError(error.message, error.code)
    if (data === null) throw new AnalyticsError("empty response")
    return data
}

const db = cache(createServerClient)

/**
 * Scope arguments for every time-based RPC. A monthly query cannot be sent
 * without its period, and the global leaderboard always sends NULL.
 * (Generated arg types cannot express a nullable parameter, hence the cast.)
 */
function scopeArgs(lb: LeaderboardContext) {
    return {
        p_kind: lb.kind,
        p_period: (lb.kind === "monthly" ? lb.period : null) as string,
    }
}

/** Nullable scrape ids: `leaderboard_diff` etc. accept NULL for "no baseline". */
const nullableId = (id: number | null) => id as number

// ---------------------------------------------------------------------------

export const listPeriods = cache(async (): Promise<PeriodInfo[]> => {
    const rows = unwrap(await db().rpc("leaderboard_periods"))
    return rows.map((r) => ({
        kind: r.kind,
        period: parsePeriod(r.period),
        firstAt: r.first_at,
        lastAt: r.last_at,
        scrapes: r.scrapes,
    }))
})

/** When the leaderboard's data starts, for the "all"/"period" presets. */
export async function firstScrapeAt(lb: LeaderboardContext) {
    const periods = await listPeriods()
    const info = periods.find(
        (p) =>
            p.kind === lb.kind &&
            (lb.kind === "global" || p.period === lb.period)
    )
    return info ? new Date(info.firstAt) : null
}

// Memoized on primitives so the table and charts of one request share a pair.
const resolvePairCached = cache(
    async (
        kind: LeaderboardContext["kind"],
        period: string | null,
        asOf: string,
        vs: string,
        vsAt: string | null
    ): Promise<ResolvedPair | null> => {
        const rows = unwrap(
            await db().rpc("resolve_scrape_pair", {
                p_kind: kind,
                p_period: period as string,
                p_vs: vs,
                p_at: asOf,
                ...(vsAt ? { p_vs_at: vsAt } : {}),
            })
        )
        const r = rows[0]
        if (!r) return null
        return {
            currId: r.curr_id,
            currAt: r.curr_at,
            period: parsePeriod(r.period),
            prevId: r.prev_id ?? null,
            prevAt: r.prev_at ?? null,
            fallback: r.fallback,
        }
    }
)

/** The snapshot at `window.to` and its baseline, both within the leaderboard's scope. */
export function resolvePair(q: AnalyticsQuery): Promise<ResolvedPair | null> {
    const { p_kind, p_period } = scopeArgs(q.leaderboard)
    const { p_vs, p_vs_at } = comparisonArgs(q.compare, q.window)
    return resolvePairCached(
        p_kind,
        p_period,
        q.window.to.toISOString(),
        p_vs,
        p_vs_at ?? null
    )
}

export const getLeaderboard = cache(
    async (q: AnalyticsQuery): Promise<LeaderboardSnapshot | null> => {
        const pair = await resolvePair(q)
        if (!pair) return null
        const diff = unwrap(
            await db().rpc("leaderboard_diff", {
                p_curr: pair.currId,
                p_prev: nullableId(pair.prevId),
            })
        ) as DiffRow[]
        return { pair, rows: toLeaderboardRows(diff, pair) }
    }
)

export async function getDistribution(
    q: AnalyticsQuery,
    bins = 20
): Promise<Distribution | null> {
    const pair = await resolvePair(q)
    if (!pair) return null
    const ids = { p_curr: pair.currId, p_prev: nullableId(pair.prevId) }
    const [hist, summary] = await Promise.all([
        db().rpc("metric_histogram", {
            ...ids,
            p_metric: q.metric,
            p_bins: bins,
        }),
        db().rpc("metric_summary", { ...ids, p_metric: q.metric }),
    ])
    const histogram: HistogramBin[] = unwrap(hist).map((b) => ({
        bin: b.bin,
        lo: b.lo,
        hi: b.hi,
        now: b.n_now,
        then: b.n_then,
    }))
    const stats = unwrap(summary)
    const side = (s: "now" | "then"): SummaryStats | null => {
        const r = stats.find((x) => x.side === s)
        return r ? { ...r, stddev: r.stddev ?? null } : null
    }
    return { pair, histogram, now: side("now"), then: side("then") }
}

export async function getSeries(q: AnalyticsQuery): Promise<SeriesPoint[]> {
    const rows = unwrap(
        await db().rpc("leaderboard_series", {
            ...scopeArgs(q.leaderboard),
            p_metric: q.metric,
            p_from: q.window.from.toISOString(),
            p_to: q.window.to.toISOString(),
            ...(q.bucket ? { p_bucket: q.bucket } : {}),
        })
    )
    return rows.map((r) => ({
        bucket: r.bucket,
        scrapeId: r.scrape_id,
        scrapedAt: r.scraped_at,
        players: r.players,
        mean: r.mean,
        min: r.min,
        p10: r.p10,
        p25: r.p25,
        median: r.median,
        p75: r.p75,
        p90: r.p90,
        max: r.max,
        top1: r.top1_points ?? null,
        top10: r.top10_points ?? null,
        top25: r.top25_points ?? null,
        top50: r.top50_points ?? null,
    }))
}

export async function getHistory(
    q: AnalyticsQuery,
    uids: number[]
): Promise<HistoryPoint[]> {
    if (uids.length === 0) return []
    const rows = unwrap(
        await db().rpc("users_history", {
            ...scopeArgs(q.leaderboard),
            p_uids: uids,
            p_from: q.window.from.toISOString(),
            p_to: q.window.to.toISOString(),
            ...(q.bucket ? { p_bucket: q.bucket } : {}),
        })
    )
    return rows.map((r) => ({
        bucket: r.bucket,
        scrapeId: r.scrape_id,
        scrapedAt: r.scraped_at,
        uid: r.uid,
        present: r.present,
        leaderboardSize: r.leaderboard_size,
        values: {
            rank: r.rank ?? null,
            total_points: r.total_points ?? null,
            solved: r.solved ?? null,
            attempted: r.attempted ?? null,
            acceptance_rate: r.acceptance_rate ?? null,
            avg_time_s: r.avg_time_s ?? null,
            avg_points: r.avg_points ?? null,
        } satisfies MetricValues,
    }))
}

export const getUserProfile = cache(
    async (uid: number): Promise<UserProfile | null> => {
        const rows = unwrap(await db().rpc("user_profile", { p_uid: uid }))
        const r = rows[0]
        if (!r) return null
        return {
            uid: r.uid,
            username: r.username,
            memberSince: r.member_since ?? null,
            firstSeen: r.first_seen ?? null,
            lastSeen: r.last_seen ?? null,
            monthlyScrapes: r.monthly_scrapes,
            globalScrapes: r.global_scrapes,
        }
    }
)
