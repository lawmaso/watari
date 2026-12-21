import type { Metadata } from "next"

import { AnalyticsToolbar } from "@/components/analytics/analytics-toolbar"
import { MetricSelect } from "@/components/analytics/metric-select"
import { PairBanner } from "@/components/analytics/pair-banner"
import { NoData, PageHeader } from "@/components/analytics/states"
import { ChartCard } from "@/components/charts/chart-card"
import { CutoffChart } from "@/components/charts/cutoff-chart"
import { DistributionTrendChart } from "@/components/charts/distribution-trend-chart"
import { HistogramChart } from "@/components/charts/histogram-chart"
import { MetricScatter } from "@/components/charts/metric-scatter"
import { SummaryTable } from "@/components/charts/summary-table"
import { loadAnalyticsPage } from "@/lib/analytics/page"
import { METRIC_META } from "@/lib/analytics/metrics"
import {
    PARAM,
    parseMetric,
    readParam,
    type SearchParams,
} from "@/lib/analytics/params"
import {
    getDistribution,
    getLeaderboard,
    getSeries,
} from "@/lib/analytics/queries"
import { formatRange, leaderboardTitle } from "@/lib/analytics/range"

export const metadata: Metadata = { title: "Charts" }

export default async function ChartsPage({
    params,
    searchParams,
}: {
    params: Promise<{ leaderboard: string }>
    searchParams: Promise<SearchParams>
}) {
    const page = await loadAnalyticsPage(params, searchParams)
    const { query, leaderboard, toolbar } = page
    const meta = METRIC_META[query.metric]
    const x = parseMetric(readParam(page.searchParams, PARAM.x), "solved")
    const y = parseMetric(readParam(page.searchParams, PARAM.y), "total_points")

    // one pair resolution, shared by the histogram, summary and scatter
    const [distribution, snapshot, series] = await Promise.all([
        getDistribution(query),
        getLeaderboard(query),
        getSeries(query),
    ])

    return (
        <>
            <PageHeader
                title={`${leaderboardTitle(leaderboard)} · charts`}
                description="Distributions and trends, computed from the same snapshots as the leaderboard."
            >
                <AnalyticsToolbar state={toolbar} metric />
            </PageHeader>

            {distribution && (
                <PairBanner
                    pair={distribution.pair}
                    compare={query.compare}
                    leaderboard={leaderboard}
                />
            )}

            <ChartCard
                title={`${meta.label} over time`}
                description={`Percentile bands [${formatRange(query.window)}]`}
            >
                <DistributionTrendChart
                    series={series}
                    metric={query.metric}
                    from={toolbar.from}
                    to={toolbar.to}
                />
            </ChartCard>

            {distribution && snapshot ? (
                <>
                    <div className="grid gap-4 lg:grid-cols-5">
                        <ChartCard
                            className="lg:col-span-3"
                            title={`${meta.label} distribution`}
                            description="Users per value range in the selected scrapes (then vs. now)"
                        >
                            <HistogramChart
                                bins={distribution.histogram}
                                metric={query.metric}
                                hasBaseline={distribution.pair.prevId !== null}
                            />
                        </ChartCard>
                        <ChartCard
                            className="lg:col-span-2"
                            title="Summary"
                            description={`${meta.description} [${meta.better} is better]`}
                        >
                            <SummaryTable
                                metric={query.metric}
                                then={distribution.then}
                                now={distribution.now}
                            />
                        </ChartCard>
                    </div>
                </>
            ) : (
                <NoData />
            )}

            <div className="grid gap-4 lg:grid-cols-2">
                <ChartCard
                    title="Points to reach each tier"
                    description="Lowest points held inside the top N."
                >
                    <CutoffChart
                        series={series}
                        from={toolbar.from}
                        to={toolbar.to}
                    />
                </ChartCard>
                <ChartCard
                    title="Metric vs metric"
                    description="Every user in the snapshot."
                    action={
                        <div className="flex flex-wrap justify-end gap-2">
                            <MetricSelect
                                value={x}
                                param={PARAM.x}
                                label="X"
                                className="min-w-0"
                            />
                            <MetricSelect
                                value={y}
                                param={PARAM.y}
                                label="Y"
                                className="min-w-0"
                            />
                        </div>
                    }
                >
                    {snapshot ? (
                        <MetricScatter
                            rows={snapshot.rows.filter(
                                (r) => r.status !== "dropped"
                            )}
                            x={x}
                            y={y}
                        />
                    ) : (
                        <NoData />
                    )}
                </ChartCard>
            </div>
        </>
    )
}
