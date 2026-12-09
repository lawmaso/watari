import type { Metadata } from "next"

import { AnalyticsToolbar } from "@/components/analytics/analytics-toolbar"
import { PairBanner } from "@/components/analytics/pair-banner"
import { NoData, PageHeader } from "@/components/analytics/states"
import { Highlights } from "@/components/leaderboard/highlights"
import { LeaderboardTable } from "@/components/leaderboard/leaderboard-table"
import { loadAnalyticsPage } from "@/lib/analytics/page"
import {
    leaderboardSlug,
    parseLeaderboardSlug,
    type SearchParams,
} from "@/lib/analytics/params"
import { getLeaderboard } from "@/lib/analytics/queries"
import { leaderboardTitle } from "@/lib/analytics/range"

type Props = {
    params: Promise<{ leaderboard: string }>
    searchParams: Promise<SearchParams>
}

export async function generateMetadata({ params }: Props): Promise<Metadata> {
    const lb = parseLeaderboardSlug((await params).leaderboard)
    return { title: lb ? leaderboardTitle(lb) : "Not found" }
}

export default async function LeaderboardPage({ params, searchParams }: Props) {
    const page = await loadAnalyticsPage(params, searchParams)
    const { query, leaderboard } = page
    const snapshot = await getLeaderboard(query)

    return (
        <>
            <PageHeader
                title={leaderboardTitle(leaderboard)}
                description={
                    leaderboard.kind === "monthly"
                        ? "Standings for this month. Every comparison stays inside the month."
                        : "All-time standings, with changes against the selected baseline."
                }
            >
                <AnalyticsToolbar state={page.toolbar} />
            </PageHeader>
            {snapshot ? (
                <>
                    <PairBanner
                        pair={snapshot.pair}
                        compare={query.compare}
                        leaderboard={leaderboard}
                    />
                    <Highlights
                        rows={snapshot.rows}
                        hasBaseline={snapshot.pair.prevId !== null}
                    />
                    <LeaderboardTable
                        rows={snapshot.rows}
                        slug={leaderboardSlug(leaderboard)}
                        hasBaseline={snapshot.pair.prevId !== null}
                    />
                </>
            ) : (
                <NoData />
            )}
        </>
    )
}
