import { ArrowLeftIcon, UserIcon } from "lucide-react"
import type { Metadata } from "next"
import Link from "next/link"
import { notFound } from "next/navigation"

import { AnalyticsToolbar } from "@/components/analytics/analytics-toolbar"
import { DeltaCell } from "@/components/analytics/delta-cell"
import { NoData, PageHeader } from "@/components/analytics/states"
import { ChartCard } from "@/components/charts/chart-card"
import { HistoryChart } from "@/components/history/history-chart"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import { computeDelta } from "@/lib/analytics/deltas"
import { pivotHistory, seriesColor } from "@/lib/analytics/history"
import { METRIC_META } from "@/lib/analytics/metrics"
import { loadAnalyticsPage } from "@/lib/analytics/page"
import { leaderboardSlug, type SearchParams } from "@/lib/analytics/params"
import { getHistory, getUserProfile } from "@/lib/analytics/queries"
import {
    formatInstant,
    formatRange,
    leaderboardTitle,
} from "@/lib/analytics/range"
import { METRICS } from "@/lib/analytics/types"

type Props = {
    params: Promise<{ leaderboard: string; uid: string }>
    searchParams: Promise<SearchParams>
}

const parseUid = (s: string) => (/^\d+$/.test(s) ? Number(s) : null)

export async function generateMetadata({ params }: Props): Promise<Metadata> {
    const uid = parseUid((await params).uid)
    const profile = uid === null ? null : await getUserProfile(uid)
    return { title: profile?.username ?? "User not found" }
}

export default async function UserPage({ params, searchParams }: Props) {
    const uid = parseUid((await params).uid)
    if (uid === null) notFound()
    const [page, profile] = await Promise.all([
        loadAnalyticsPage(params, searchParams),
        getUserProfile(uid),
    ])
    if (!profile) notFound()

    const { query, leaderboard, toolbar } = page
    const points = await getHistory(query, [uid])
    const seen = points.filter((p) => p.present)
    const first = seen[0]
    const last = seen.at(-1)
    const series = [{ uid, label: profile.username, color: seriesColor(0) }]
    const slug = leaderboardSlug(leaderboard)

    return (
        <>
            <div>
                <Button
                    variant="ghost"
                    size="sm"
                    className="-ml-2"
                    nativeButton={false}
                    render={<Link href={`/${slug}`} />}
                >
                    <ArrowLeftIcon /> {leaderboardTitle(leaderboard)}
                </Button>
            </div>
            <PageHeader
                title={
                    <span className="flex items-center gap-3">
                        <UserIcon className="size-6" />
                        {profile.username}
                        {last?.values.rank && (
                            <Badge variant="secondary" className="font-mono">
                                #{last.values.rank}
                            </Badge>
                        )}
                    </span>
                }
                description={`UID ${profile.uid}${profile.memberSince ? ` · member since ${profile.memberSince}` : ""}`}
            >
                <AnalyticsToolbar state={toolbar} compare={false} />
            </PageHeader>

            <Card size="sm">
                <CardContent className="grid grid-cols-2 gap-4 text-xs sm:grid-cols-4">
                    <Fact
                        label="First seen"
                        value={
                            profile.firstSeen
                                ? `${formatInstant(profile.firstSeen)} ET`
                                : "—"
                        }
                    />
                    <Fact
                        label="Last seen"
                        value={
                            profile.lastSeen
                                ? `${formatInstant(profile.lastSeen)} ET`
                                : "—"
                        }
                    />
                    <Fact
                        label="Global scrapes"
                        value={String(profile.globalScrapes)}
                    />
                    <Fact
                        label="Monthly scrapes"
                        value={String(profile.monthlyScrapes)}
                    />
                </CardContent>
            </Card>

            {seen.length === 0 ? (
                <NoData
                    title="Not on this leaderboard"
                    description={`${profile.username} was not on the ${leaderboardTitle(leaderboard).toLowerCase()} during ${formatRange(query.window)}.`}
                />
            ) : (
                <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
                    {METRICS.map((m) => {
                        const meta = METRIC_META[m]
                        const now = last?.values[m] ?? null
                        return (
                            <ChartCard
                                key={m}
                                title={meta.label}
                                description={
                                    <span className="flex items-center gap-2">
                                        <span className="text-sm font-medium text-foreground tabular-nums">
                                            {now === null
                                                ? "—"
                                                : meta.format(now)}
                                        </span>
                                        <DeltaCell
                                            metric={m}
                                            delta={computeDelta(
                                                m,
                                                now,
                                                first?.values[m] ?? null,
                                                true
                                            )}
                                            className="text-xs"
                                        />
                                        <span>in range</span>
                                    </span>
                                }
                            >
                                <HistoryChart
                                    data={pivotHistory(points, m)}
                                    series={series}
                                    metric={m}
                                    from={toolbar.from}
                                    to={toolbar.to}
                                    // legend={false}
                                    className="h-48"
                                />
                            </ChartCard>
                        )
                    })}
                </div>
            )}
        </>
    )
}

function Fact({ label, value }: { label: string; value: string }) {
    return (
        <div className="flex flex-col gap-0.5">
            <span className="text-muted-foreground">{label}</span>
            <span className="font-medium tabular-nums">{value}</span>
        </div>
    )
}
