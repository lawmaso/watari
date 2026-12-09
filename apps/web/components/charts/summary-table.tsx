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
    { key: "max", label: "Max" },
    { key: "p90", label: "90th pct" },
    { key: "p75", label: "75th pct" },
    { key: "median", label: "Median" },
    { key: "mean", label: "Mean" },
    { key: "p25", label: "25th pct" },
    { key: "p10", label: "10th pct" },
    { key: "min", label: "Min" },
    { key: "stddev", label: "Std dev" },
]

/** Percentiles of the metric, now vs baseline, from `metric_summary`. */
export function SummaryTable({
    metric,
    now,
    then,
}: {
    metric: Metric
    now: SummaryStats | null
    then: SummaryStats | null
}) {
    const meta = METRIC_META[metric]
    const fmt = (v: number | null | undefined) =>
        v === null || v === undefined ? "—" : meta.format(v)

    return (
        <Table>
            <TableHeader>
                <TableRow className="hover:bg-transparent">
                    <TableHead>Statistic</TableHead>
                    <TableHead className="text-right">Snapshot</TableHead>
                    <TableHead className="text-right">Baseline</TableHead>
                    <TableHead className="text-right">Change</TableHead>
                </TableRow>
            </TableHeader>
            <TableBody>
                <TableRow>
                    <TableCell className="text-muted-foreground">
                        Users
                    </TableCell>
                    <TableCell className="text-right tabular-nums">
                        {now?.n ?? "—"}
                    </TableCell>
                    <TableCell className="text-right tabular-nums">
                        {then?.n ?? "—"}
                    </TableCell>
                    <TableCell className="text-right text-muted-foreground tabular-nums">
                        {now && then
                            ? `${now.n - then.n >= 0 ? "+" : "−"}${Math.abs(now.n - then.n)}`
                            : "—"}
                    </TableCell>
                </TableRow>
                {ROWS.map(({ key, label }) => {
                    const a = now?.[key] ?? null
                    const b = then?.[key] ?? null
                    return (
                        <TableRow key={key}>
                            <TableCell className="text-muted-foreground">
                                {label}
                            </TableCell>
                            <TableCell className="text-right tabular-nums">
                                {fmt(a)}
                            </TableCell>
                            <TableCell className="text-right text-muted-foreground tabular-nums">
                                {fmt(b)}
                            </TableCell>
                            <TableCell className="text-right">
                                {key === "stddev" ? (
                                    <span className="text-muted-foreground tabular-nums">
                                        {a !== null && b !== null
                                            ? meta.formatDelta(a - b)
                                            : "—"}
                                    </span>
                                ) : (
                                    <DeltaCell
                                        metric={metric}
                                        delta={computeDelta(
                                            metric,
                                            a,
                                            b,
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
