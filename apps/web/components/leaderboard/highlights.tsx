import {
    Card,
    CardContent,
    CardDescription,
    CardHeader,
    CardTitle,
} from "@/components/ui/card"
import { DeltaCell } from "@/components/analytics/delta-cell"
import { computeDelta } from "@/lib/analytics/deltas"
import { METRIC_META } from "@/lib/analytics/metrics"
import type { LeaderboardRow, Metric } from "@/lib/analytics/types"

function median(xs: number[]) {
    if (xs.length === 0) return null
    const s = [...xs].sort((a, b) => a - b)
    const mid = Math.floor(s.length / 2)
    return s.length % 2 ? s[mid] : (s[mid - 1] + s[mid]) / 2
}

const present = (rows: LeaderboardRow[], m: Metric, side: "values" | "prev") =>
    rows.flatMap((r) => (r[side][m] === null ? [] : [r[side][m]!]))

/** Headline numbers for the snapshot, derived from the same rows as the table. */
export function Highlights({
    rows,
    hasBaseline,
}: {
    rows: LeaderboardRow[]
    hasBaseline: boolean
}) {
    const now = rows.filter((r) => r.status !== "dropped")
    const before = rows.filter((r) => r.status !== "new")
    const nNew = rows.filter((r) => r.status === "new").length
    const nDropped = rows.filter((r) => r.status === "dropped").length

    const leader = now.find((r) => r.values.rank === 1)
    const medNow = median(present(now, "total_points", "values"))
    const medThen = median(present(before, "total_points", "prev"))

    const climber = [...now]
        .filter((r) => r.deltas.rank.kind === "value" && r.deltas.rank.abs < 0)
        .sort((a, b) => {
            const da = a.deltas.rank,
                db = b.deltas.rank
            return (
                (da.kind === "value" ? da.abs : 0) -
                (db.kind === "value" ? db.abs : 0)
            )
        })[0]
    const gainer = [...now]
        .filter((r) => r.deltas.total_points.kind === "value")
        .sort((a, b) => {
            const da = a.deltas.total_points,
                db = b.deltas.total_points
            return (
                (db.kind === "value" ? db.abs : 0) -
                (da.kind === "value" ? da.abs : 0)
            )
        })[0]

    const pts = METRIC_META.total_points
    return (
        <div className="grid grid-cols-2 gap-4 lg:grid-cols-4">
            <Stat label="Players" value={String(now.length)}>
                {hasBaseline && (nNew > 0 || nDropped > 0) ? (
                    <span>
                        <span className="text-trend-up">+{nNew} new</span> ·{" "}
                        <span className="text-trend-down">
                            −{nDropped} dropped
                        </span>
                    </span>
                ) : (
                    "No entries or exits"
                )}
            </Stat>
            <Stat
                label="Leader"
                value={leader?.username ?? "—"}
                sub={
                    leader
                        ? `${pts.format(leader.values.total_points ?? 0)} pts`
                        : undefined
                }
            >
                {leader && (
                    <DeltaCell
                        metric="total_points"
                        delta={leader.deltas.total_points}
                    />
                )}
            </Stat>
            <Stat
                label="Median points"
                value={medNow === null ? "—" : pts.format(medNow)}
            >
                {medNow !== null && (
                    <DeltaCell
                        metric="total_points"
                        delta={computeDelta(
                            "total_points",
                            medNow,
                            medThen,
                            hasBaseline
                        )}
                    />
                )}
            </Stat>
            <Stat
                label="Top mover"
                value={climber?.username ?? gainer?.username ?? "—"}
            >
                {climber ? (
                    <span className="inline-flex items-center gap-1">
                        <DeltaCell metric="rank" delta={climber.deltas.rank} />{" "}
                        places
                    </span>
                ) : gainer ? (
                    <DeltaCell
                        metric="total_points"
                        delta={gainer.deltas.total_points}
                    />
                ) : (
                    "No movement"
                )}
            </Stat>
        </div>
    )
}

function Stat({
    label,
    value,
    sub,
    children,
}: {
    label: string
    value: string
    sub?: string
    children?: React.ReactNode
}) {
    return (
        <Card size="sm">
            <CardHeader>
                <CardDescription>{label}</CardDescription>
                <CardTitle className="truncate text-xl font-semibold tabular-nums">
                    {value}
                    {sub && (
                        <span className="ml-2 text-xs font-normal text-muted-foreground">
                            {sub}
                        </span>
                    )}
                </CardTitle>
            </CardHeader>
            <CardContent className="text-xs text-muted-foreground">
                {children}
            </CardContent>
        </Card>
    )
}
