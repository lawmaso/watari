import type { Metadata } from "next"

import { AnalyticsToolbar } from "@/components/analytics/analytics-toolbar"
import { NoData, PageHeader } from "@/components/analytics/states"
import { ChartCard } from "@/components/charts/chart-card"
import { HistoryChart } from "@/components/history/history-chart"
import { MovementTable } from "@/components/history/movement-table"
import { UserPicker } from "@/components/history/user-picker"
import {
    pivotHistory,
    seriesColor,
    summarizeMovement,
} from "@/lib/analytics/history"
import { METRIC_META } from "@/lib/analytics/metrics"
import { resolveNames } from "@/lib/analytics/names"
import { loadAnalyticsPage } from "@/lib/analytics/page"
import {
    leaderboardSlug,
    PARAM,
    parseUids,
    readParam,
    type SearchParams,
} from "@/lib/analytics/params"
import { getHistory, getLeaderboard } from "@/lib/analytics/queries"
import { formatRange, leaderboardTitle } from "@/lib/analytics/range"

export const metadata: Metadata = { title: "History" }

const DEFAULT_USERS = 5

export default async function HistoryPage({
    params,
    searchParams,
}: {
    params: Promise<{ leaderboard: string }>
    searchParams: Promise<SearchParams>
}) {
    const page = await loadAnalyticsPage(params, searchParams)
    const { query, leaderboard, toolbar } = page
    const slug = leaderboardSlug(leaderboard)

    const snapshot = await getLeaderboard(query)
    const current = (snapshot?.rows ?? []).filter((r) => r.status !== "dropped")
    const requested = parseUids(readParam(page.searchParams, PARAM.uids))
    const uids = requested.length
        ? requested
        : current
              .filter(
                  (r) =>
                      r.values.rank !== null && r.values.rank <= DEFAULT_USERS
              )
              .sort((a, b) => a.values.rank! - b.values.rank!)
              .map((r) => r.uid)

    const [points, names] = await Promise.all([
        getHistory(query, uids),
        resolveNames(uids, snapshot?.rows),
    ])
    const series = uids.map((uid, i) => ({
        uid,
        label: names[uid] ?? String(uid),
        color: seriesColor(i),
    }))
    const meta = METRIC_META[query.metric]

    return (
        <>
            <PageHeader
                title={`${leaderboardTitle(leaderboard)} · history`}
                description={
                    leaderboard.kind === "monthly"
                        ? "How users moved during the month. Gaps mean the user was off the leaderboard."
                        : "How users moved over time. Gaps mean the user was off the leaderboard."
                }
            >
                <AnalyticsToolbar state={toolbar} compare={false} metric>
                    <UserPicker
                        users={current.map((r) => ({
                            uid: r.uid,
                            username: r.username,
                            rank: r.values.rank,
                        }))}
                        selected={uids}
                        names={names}
                    />
                </AnalyticsToolbar>
            </PageHeader>

            {uids.length === 0 ? (
                <NoData
                    title="No users selected"
                    description="Pick users to compare their history."
                />
            ) : (
                <>
                    <ChartCard
                        title={`${meta.label} over time`}
                        description={`${formatRange(query.window)}${requested.length ? "" : ` · top ${DEFAULT_USERS} right now`}`}
                    >
                        <HistoryChart
                            data={pivotHistory(points, query.metric)}
                            series={series}
                            metric={query.metric}
                            from={toolbar.from}
                            to={toolbar.to}
                        />
                    </ChartCard>
                    <ChartCard
                        title="Leaderboard movement"
                        description="First and last appearance in the range."
                    >
                        <MovementTable
                            movements={summarizeMovement(
                                points,
                                uids,
                                query.metric
                            )}
                            names={names}
                            metric={query.metric}
                            userHref={(uid) => `/${slug}/users/${uid}`}
                        />
                    </ChartCard>
                </>
            )}
        </>
    )
}
