import Link from "next/link"

import { DeltaCell } from "@/components/analytics/delta-cell"
import {
    Table,
    TableBody,
    TableCell,
    TableHead,
    TableHeader,
    TableRow,
} from "@/components/ui/table"
import { computeDelta } from "@/lib/analytics/deltas"
import { seriesColor, type Movement } from "@/lib/analytics/history"
import { METRIC_META } from "@/lib/analytics/metrics"
import type { Metric } from "@/lib/analytics/types"

const rank = (r: number | null) => (r === null ? "—" : `#${r}`)

/** Leaderboard position and metric change per user across the window. */
export function MovementTable({
    movements,
    names,
    metric,
    userHref,
}: {
    movements: Movement[]
    names: Record<number, string>
    metric: Metric
    userHref: (uid: number) => string
}) {
    const meta = METRIC_META[metric]
    return (
        <Table>
            <TableHeader>
                <TableRow className="hover:bg-transparent">
                    <TableHead>User</TableHead>
                    <TableHead className="text-right">Start</TableHead>
                    <TableHead className="text-right">End</TableHead>
                    <TableHead className="text-right">Moved</TableHead>
                    <TableHead className="text-right">Best</TableHead>
                    <TableHead className="text-right">Worst</TableHead>
                    {metric !== "rank" && (
                        <TableHead className="text-center">
                            {meta.short} change
                        </TableHead>
                    )}
                    <TableHead className="text-right">Seen</TableHead>
                </TableRow>
            </TableHeader>
            <TableBody>
                {movements.map((m, i) => (
                    <TableRow key={m.uid}>
                        <TableCell>
                            <Link
                                href={userHref(m.uid)}
                                className="flex items-center gap-2 font-medium underline-offset-4 hover:underline"
                            >
                                <span
                                    className="size-2 rounded-full"
                                    style={{ background: seriesColor(i) }}
                                />
                                {names[m.uid] ?? m.uid}
                            </Link>
                        </TableCell>
                        <TableCell className="text-right font-mono tabular-nums">
                            {rank(m.first)}
                        </TableCell>
                        <TableCell className="text-right font-mono tabular-nums">
                            {rank(m.last)}
                        </TableCell>
                        <TableCell className="text-right">
                            <DeltaCell
                                metric="rank"
                                delta={computeDelta(
                                    "rank",
                                    m.last,
                                    m.first,
                                    m.present > 0
                                )}
                                className="text-xs"
                            />
                        </TableCell>
                        <TableCell className="text-right font-mono tabular-nums">
                            {rank(m.best)}
                        </TableCell>
                        <TableCell className="text-right font-mono text-muted-foreground tabular-nums">
                            {rank(m.worst)}
                        </TableCell>
                        {metric !== "rank" && (
                            <TableCell>
                                <div className="grid grid-cols-2 items-center gap-x-3">
                                    <span className="text-right text-muted-foreground tabular-nums">
                                        {m.metricLast === null ? "—" : meta.format(m.metricLast)}
                                    </span>
                                    <div className="flex justify-start">
                                        <DeltaCell
                                            metric={metric}
                                            delta={computeDelta(
                                                metric,
                                                m.metricLast,
                                                m.metricFirst,
                                                m.present > 0
                                            )}
                                        />
                                    </div>
                                </div>
                            </TableCell>
                        )}
                        <TableCell className="text-right text-muted-foreground tabular-nums">
                            {m.present}/{m.buckets}
                        </TableCell>
                    </TableRow>
                ))}
            </TableBody>
        </Table>
    )
}
