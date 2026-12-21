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
import { METRIC_META } from "@/lib/analytics/metrics"
import type { Metric, SummaryStats } from "@/lib/analytics/types"

const ROWS: { key: keyof SummaryStats; label: string }[] = [
    { key: "min", label: "Min" },
    { key: "p10", label: "p10" },
    { key: "p25", label: "p25" },
    { key: "median", label: "p50" },
    { key: "p75", label: "p75" },
    { key: "p90", label: "p90" },
    { key: "max", label: "Max" },
    { key: "mean", label: "Mean" },
    { key: "stddev", label: "Std dev" },
]

/** Percentiles of the metric, now vs baseline, from `metric_summary`. */
export function SummaryTable({
    metric,
    then,
    now,
}: {
    metric: Metric
    then: SummaryStats | null
    now: SummaryStats | null
}) {
    const meta = METRIC_META[metric]
    const fmt = (v: number | null | undefined) =>
        v === null || v === undefined ? "—" : meta.format(v)

    return (
        <Table>
            <TableHeader>
                <TableRow className="hover:bg-transparent">
                    <TableHead>Statistic</TableHead>
                    <TableHead className="text-right">Then</TableHead>
                    <TableHead className="text-right">Now</TableHead>
                    <TableHead className="text-right">Change</TableHead>
                </TableRow>
            </TableHeader>
            <TableBody>
                <TableRow>
                    <TableCell className="text-muted-foreground">
                        Users
                    </TableCell>
                    <TableCell className="text-right text-muted-foreground tabular-nums">
                        {then?.n ?? "—"}
                    </TableCell>
                    <TableCell className="text-right tabular-nums">
                        {now?.n ?? "—"}
                    </TableCell>
                    <TableCell className="text-right text-muted-foreground tabular-nums">
                        {now && then
                            ? `${now.n - then.n >= 0 ? "+" : "-"}${Math.abs(now.n - then.n)}`
                            : "—"}
                    </TableCell>
                </TableRow>
                {ROWS.map(({ key, label }) => {
                    const a = then?.[key] ?? null
                    const b = now?.[key] ?? null
                    return (
                        <TableRow key={key}>
                            <TableCell className="text-muted-foreground">
                                {label}
                            </TableCell>
                            <TableCell className="text-right text-muted-foreground tabular-nums">
                                {fmt(a)}
                            </TableCell>
                            <TableCell className="text-right tabular-nums">
                                {fmt(b)}
                            </TableCell>
                            <TableCell className="text-right">
                                {key === "stddev" ? (
                                    <span className="text-muted-foreground tabular-nums">
                                        {a !== null && b !== null
                                            ? meta.formatDelta(b - a)
                                            : "—"}
                                    </span>
                                ) : (
                                    <DeltaCell
                                        metric={metric}
                                        delta={computeDelta(
                                            metric,
                                            b,
                                            a,
                                            then !== null
                                        )}
                                        className="text-xs"
                                    />
                                )}
                            </TableCell>
                        </TableRow>
                    )
                })}
            </TableBody>
        </Table>
    )
}
