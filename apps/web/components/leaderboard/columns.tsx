"use client"

import type { Column, ColumnDef } from "@tanstack/react-table"
import { formatDistanceToNowStrict } from "date-fns"
import {
    ArrowDownIcon,
    ArrowUpDownIcon,
    ArrowUpIcon,
    ChevronsUpDownIcon,
} from "lucide-react"
import Link from "next/link"

import { DeltaCell, type DeltaFormat } from "@/components/analytics/delta-cell"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Checkbox } from "@/components/ui/checkbox"
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuGroup,
    DropdownMenuItem,
    DropdownMenuLabel,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { deltaSortKey } from "@/lib/analytics/deltas"
import { METRIC_META } from "@/lib/analytics/metrics"
import {
    METRICS,
    type LeaderboardRow,
    type Metric,
} from "@/lib/analytics/types"
import { cn } from "@/lib/utils"

/** Id of the hidden column that sorts a metric by its change. */
export const deltaColumnId = (m: Metric) => `${m}:delta`
export const DELTA_COLUMN_IDS = METRICS.map(deltaColumnId)

export interface ColumnOptions {
    /** Builds the link to a user's page. */
    userHref: (uid: number) => string
    deltaFormat: DeltaFormat
    hasBaseline: boolean
}

function SortIcon({ dir }: { dir: false | "asc" | "desc" }) {
    if (dir === "asc") return <ArrowUpIcon />
    if (dir === "desc") return <ArrowDownIcon />
    return <ChevronsUpDownIcon className="opacity-40" />
}

/**
 * Header for a metric: sorts by the value, or by its change through the
 * metric's hidden delta column.
 */
function MetricHeader({
    metric,
    column,
    deltaColumn,
    hasBaseline,
}: {
    metric: Metric
    column: Column<LeaderboardRow, unknown>
    deltaColumn: Column<LeaderboardRow, unknown> | undefined
    hasBaseline: boolean
}) {
    const meta = METRIC_META[metric]
    const byValue = column.getIsSorted()
    const byDelta = deltaColumn?.getIsSorted() ?? false
    const isRank = metric === "rank"
    const sortBy = (
        col: Column<LeaderboardRow, unknown> | undefined,
        desc: boolean
    ) => col?.toggleSorting(desc, false)

    return (
        <DropdownMenu>
            <DropdownMenuTrigger
                render={
                    <Button
                        variant="ghost"
                        size="xs"
                        className={cn(
                            "-mx-2 h-7 gap-1 font-medium",
                            !isRank && "ml-auto",
                            (byValue || byDelta) && "text-foreground"
                        )}
                    />
                }
            >
                {meta.short}
                {byDelta ? (
                    <span className="inline-flex items-center text-[10px]">
                        Δ<SortIcon dir={byDelta} />
                    </span>
                ) : (
                    <SortIcon dir={byValue} />
                )}
            </DropdownMenuTrigger>
            <DropdownMenuContent
                align={isRank ? "start" : "end"}
                className="w-52"
            >
                <DropdownMenuGroup>
                    <DropdownMenuLabel>{meta.label}</DropdownMenuLabel>
                    <DropdownMenuItem
                        onClick={() => sortBy(column, meta.better === "higher")}
                    >
                        <ArrowUpDownIcon /> Best first
                    </DropdownMenuItem>
                    <DropdownMenuItem
                        onClick={() => sortBy(column, meta.better !== "higher")}
                    >
                        <ArrowUpDownIcon /> Worst first
                    </DropdownMenuItem>
                </DropdownMenuGroup>
                <DropdownMenuSeparator />
                <DropdownMenuGroup>
                    <DropdownMenuLabel>Change</DropdownMenuLabel>
                    <DropdownMenuItem
                        disabled={!hasBaseline}
                        onClick={() =>
                            sortBy(deltaColumn, meta.better === "higher")
                        }
                    >
                        <ArrowUpIcon className="text-trend-up" />
                        {isRank ? "Most places gained" : "Biggest improvement"}
                    </DropdownMenuItem>
                    <DropdownMenuItem
                        disabled={!hasBaseline}
                        onClick={() =>
                            sortBy(deltaColumn, meta.better !== "higher")
                        }
                    >
                        <ArrowDownIcon className="text-trend-down" />
                        {isRank ? "Most places lost" : "Biggest decline"}
                    </DropdownMenuItem>
                </DropdownMenuGroup>
                {(byValue || byDelta) && (
                    <>
                        <DropdownMenuSeparator />
                        <DropdownMenuItem
                            onClick={() => {
                                column.clearSorting()
                                deltaColumn?.clearSorting()
                            }}
                        >
                            Clear sort
                        </DropdownMenuItem>
                    </>
                )}
            </DropdownMenuContent>
        </DropdownMenu>
    )
}

function metricColumn(
    metric: Metric,
    opts: ColumnOptions
): ColumnDef<LeaderboardRow> {
    const meta = METRIC_META[metric]
    return {
        id: metric,
        accessorFn: (r) => r.values[metric] ?? undefined,
        sortUndefined: "last",
        header: ({ column, table }) => (
            <MetricHeader
                metric={metric}
                column={column}
                deltaColumn={table.getColumn(deltaColumnId(metric))}
                hasBaseline={opts.hasBaseline}
            />
        ),
        cell: ({ row }) => {
            const r = row.original
            const v = r.values[metric]
            const shown = v ?? r.prev[metric]
            return (
                <div className="flex flex-col items-end gap-0.5 leading-tight">
                    <span
                        className={cn(
                            "tabular-nums",
                            v === null && "text-muted-foreground line-through"
                        )}
                    >
                        {shown === null ? "—" : meta.format(shown)}
                    </span>
                    {r.status === "same" && (
                        <DeltaCell
                            metric={metric}
                            delta={r.deltas[metric]}
                            format={opts.deltaFormat}
                            hideFlat
                            className="text-[11px]"
                        />
                    )}
                </div>
            )
        },
        meta: { align: "right" },
    }
}

function deltaColumn(metric: Metric): ColumnDef<LeaderboardRow> {
    return {
        id: deltaColumnId(metric),
        accessorFn: (r) => deltaSortKey(r.deltas[metric]),
        sortUndefined: "last",
        enableHiding: true,
    }
}

export function buildColumns(opts: ColumnOptions): ColumnDef<LeaderboardRow>[] {
    return [
        {
            id: "select",
            enableSorting: false,
            header: ({ table }) => (
                <Checkbox
                    aria-label="Clear selection"
                    checked={
                        table.getIsSomeRowsSelected() ||
                        table.getIsAllRowsSelected()
                    }
                    indeterminate={table.getIsSomeRowsSelected()}
                    disabled={
                        !table.getIsSomeRowsSelected() &&
                        !table.getIsAllRowsSelected()
                    }
                    onCheckedChange={() => table.resetRowSelection()}
                />
            ),
            cell: ({ row }) => (
                <Checkbox
                    aria-label={`Select ${row.original.username}`}
                    checked={row.getIsSelected()}
                    disabled={!row.getCanSelect()}
                    onCheckedChange={(v) => row.toggleSelected(!!v)}
                />
            ),
        },
        {
            ...metricColumn("rank", opts),
            cell: ({ row }) => {
                const r = row.original
                return (
                    <div className="flex items-center gap-2">
                        <span
                            className={cn(
                                "min-w-8 font-mono font-medium tabular-nums",
                                r.values.rank === null &&
                                    "text-muted-foreground"
                            )}
                        >
                            {r.values.rank === null ? "—" : `#${r.values.rank}`}
                        </span>
                        {r.status === "same" && (
                            <DeltaCell
                                metric="rank"
                                delta={r.deltas.rank}
                                className="text-[11px]"
                            />
                        )}
                    </div>
                )
            },
            meta: { align: "left" },
        },
        {
            id: "username",
            accessorKey: "username",
            header: ({ column }) => (
                <Button
                    variant="ghost"
                    size="xs"
                    className="-mx-2 h-7 gap-1 font-medium"
                    onClick={() =>
                        column.toggleSorting(column.getIsSorted() === "asc")
                    }
                >
                    User <SortIcon dir={column.getIsSorted()} />
                </Button>
            ),
            cell: ({ row }) => {
                const r = row.original
                return (
                    <div className="flex items-center gap-2">
                        <Link
                            href={opts.userHref(r.uid)}
                            className="font-medium underline-offset-4 hover:underline"
                        >
                            {r.username}
                        </Link>
                        {r.status !== "same" && (
                            <Badge
                                variant={
                                    r.status === "new" ? "secondary" : "outline"
                                }
                                className="h-4 px-1 text-[10px] uppercase"
                            >
                                {r.status}
                            </Badge>
                        )}
                    </div>
                )
            },
        },
        ...METRICS.filter((m) => m !== "rank").map((m) =>
            metricColumn(m, opts)
        ),
        {
            id: "last_active",
            accessorFn: (r) =>
                r.lastActive ? Date.parse(r.lastActive) : undefined,
            sortUndefined: "last",
            header: ({ column }) => (
                <Button
                    variant="ghost"
                    size="xs"
                    className="-mx-2 ml-auto h-7 gap-1 font-medium"
                    onClick={() =>
                        column.toggleSorting(column.getIsSorted() !== "desc")
                    }
                >
                    Last active <SortIcon dir={column.getIsSorted()} />
                </Button>
            ),
            cell: ({ row }) => {
                const iso = row.original.lastActive
                return (
                    <span
                        className="text-muted-foreground tabular-nums"
                        title={iso ?? undefined}
                    >
                        {iso
                            ? formatDistanceToNowStrict(new Date(iso), {
                                  addSuffix: true,
                              })
                            : "—"}
                    </span>
                )
            },
            meta: { align: "right" },
        },
        ...METRICS.map(deltaColumn),
    ]
}
