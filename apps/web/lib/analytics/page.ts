import "server-only"

import { notFound } from "next/navigation"

import {
    parseAnalyticsQuery,
    parseLeaderboardSlug,
    serializeComparison,
    serializeRangeSpec,
    type SearchParams,
} from "./params"
import { firstScrapeAt } from "./queries"
import { etDay, periodOf, scopeBounds } from "./range"
import type { AnalyticsQuery, LeaderboardContext } from "./types"

/** Serializable analytics state handed to the client toolbar. */
export interface ToolbarState {
    leaderboard: LeaderboardContext
    range: string
    from: string
    to: string
    /** Selectable ET days for a custom range, inclusive. */
    minDay: string
    maxDay: string
    compare: string
    metric: string
}

export interface AnalyticsPage {
    leaderboard: LeaderboardContext
    searchParams: SearchParams
    query: AnalyticsQuery
    toolbar: ToolbarState
    /** Whether the leaderboard still receives scrapes (global, or the current month). */
    live: boolean
}

/** Parses route params and the URL into a validated, scoped analytics query. */
export async function loadAnalyticsPage(
    params: Promise<{ leaderboard: string }>,
    searchParams: Promise<SearchParams>
): Promise<AnalyticsPage> {
    const leaderboard = parseLeaderboardSlug((await params).leaderboard)
    if (!leaderboard) notFound()

    const sp = await searchParams
    const now = new Date()
    const firstAt = await firstScrapeAt(leaderboard)
    const query = parseAnalyticsQuery(leaderboard, sp, { now, firstAt })
    const bounds = scopeBounds(leaderboard, now)
    const minFrom = firstAt && firstAt > bounds.from ? firstAt : bounds.from

    return {
        leaderboard,
        searchParams: sp,
        query,
        live:
            leaderboard.kind === "global" ||
            leaderboard.period === periodOf(now),
        toolbar: {
            leaderboard,
            range: serializeRangeSpec(query.rangeSpec),
            from: query.window.from.toISOString(),
            to: query.window.to.toISOString(),
            minDay: etDay(minFrom),
            maxDay: etDay(new Date(bounds.to.getTime() - 1)),
            compare: serializeComparison(query.compare),
            metric: query.metric,
        },
    }
}
