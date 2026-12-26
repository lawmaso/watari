import Link from "next/link"

import {
    Card,
    CardContent,
    CardDescription,
    CardHeader,
    CardTitle,
} from "@/components/ui/card"
import { DeltaCell } from "@/components/analytics/delta-cell"
import {
    biggestDrop,
    highestEntry,
    highestExit,
    smallestGap,
    topMover,
} from "@/lib/analytics/highlights"
import { METRIC_META } from "@/lib/analytics/metrics"
import {
    METRICS,
    type LeaderboardRow,
    type Metric,
} from "@/lib/analytics/types"

const MOVER_LABEL: Record<Metric, string> = {
    rank: "Largest climb",
    total_points: "Most points gained",
    solved: "Most solved",
    attempted: "Most attempted",
    acceptance_rate: "Largest acceptance gain",
    avg_time_s: "Largest speed-up",
    avg_points: "Largest avg points gain",
}

const points = METRIC_META.total_points.format
const rank = METRIC_META.rank.format

/**
 * What stands out in the snapshot, derived from the same rows as the table.
 * Highlights that nobody qualifies for are left out.
 */
export function Highlights({
    rows,
    slug,
    hasBaseline,
}: {
    rows: LeaderboardRow[]
    slug: string
    hasBaseline: boolean
}) {
    const nPlayers = rows.filter((r) => r.status !== "dropped").length
    const nNew = rows.filter((r) => r.status === "new").length
    const nDropped = rows.filter((r) => r.status === "dropped").length

    const closest = smallestGap(rows)
    const drop = biggestDrop(rows)
    const entry = highestEntry(rows)
    const exit = highestExit(rows)

    const user = (r: LeaderboardRow, includeRank: boolean = true, includeUsername: boolean = true) => (
        <Link
            href={`/${slug}/users/${r.uid}`}
            className="underline-offset-4 hover:underline"
        >
            {[includeRank && `#${r.values.rank}`, includeUsername && r.username]
                .filter(Boolean)
                .join(" ")
            }
        </Link>
    )

    const movement = (r: LeaderboardRow, metric: Metric) => {
        const value = r.values[metric]
        return (
            <span className="flex items-center gap-1.5">
                <DeltaCell metric={metric} delta={r.deltas[metric]} />
                {value !== null && `to ${METRIC_META[metric].format(value)}`}
            </span>
        )
    }

    return (
        <div
            tabIndex={0}
            className="flex scroll-px-px [scrollbar-width:thin] gap-4 overflow-x-scroll p-px pb-3 outline-none focus-visible:ring-1 focus-visible:ring-ring"
        >
            <Stat label="Players" value={nPlayers}>
                {!hasBaseline ? (
                    "Nothing to compare with"
                ) : nNew > 0 || nDropped > 0 ? (
                    <>
                        <span className="text-trend-up">+{nNew} new</span> ·{" "}
                        <span className="text-trend-down">
                            -{nDropped} dropped
                        </span>
                    </>
                ) : (
                    "No entries or exits"
                )}
            </Stat>
            {closest && (
                <Stat
                    label="Smallest gap"
                    value={`${points(closest.gap)} pts`}
                >
                    {user(closest.chaser, true, false)} behind {user(closest.target, true, false)}
                </Stat>
            )}
            {METRICS.map((metric) => {
                const mover = topMover(rows, metric)
                return (
                    mover && (
                        <Stat
                            key={metric}
                            label={MOVER_LABEL[metric]}
                            value={user(mover, metric !== "rank")}
                        >
                            {movement(mover, metric)}
                        </Stat>
                    )
                )
            })}
            {drop && (
                <Stat label="Largest drop" value={user(drop, false)}>
                    {movement(drop, "rank")}
                </Stat>
            )}
            {entry && (
                <Stat label="Highest entry" value={user(entry, false)}>
                    Joined at {rank(entry.values.rank!)}
                </Stat>
            )}
            {exit && (
                <Stat label="Highest exit" value={user(exit, false)}>
                    Was {rank(exit.prev.rank!)}
                </Stat>
            )}
        </div>
    )
}

function Stat({
    label,
    value,
    children,
}: {
    label: React.ReactNode
    value: React.ReactNode
    children?: React.ReactNode
}) {
    return (
        <Card size="sm" className="w-64 shrink-0">
            <CardHeader>
                <CardDescription className="truncate">{label}</CardDescription>
                <CardTitle className="truncate text-xl font-semibold tabular-nums">
                    {value}
                </CardTitle>
            </CardHeader>
            <CardContent className="-mb-1 truncate pb-1 text-xs text-muted-foreground tabular-nums">
                {children}
            </CardContent>
        </Card>
    )
}
