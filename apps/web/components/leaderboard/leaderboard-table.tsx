"use client"

import {
    flexRender,
    getCoreRowModel,
    getFilteredRowModel,
    getPaginationRowModel,
    getSortedRowModel,
    useReactTable,
    type RowSelectionState,
    type SortingState,
} from "@tanstack/react-table"
import {
    CalendarFoldIcon,
    ChevronLeftIcon,
    ChevronRightIcon,
    DiffIcon,
    PercentIcon,
    SearchIcon,
} from "lucide-react"
import Link from "next/link"
import { useSearchParams } from "next/navigation"
import { useMemo, useState } from "react"

import type { DeltaFormat } from "@/components/analytics/delta-cell"
import { Button } from "@/components/ui/button"
import {
    InputGroup,
    InputGroupAddon,
    InputGroupInput,
} from "@/components/ui/input-group"
import { Label } from "@/components/ui/label"
import {
    Select,
    SelectContent,
    SelectItem,
    SelectTrigger,
    SelectValue,
} from "@/components/ui/select"
import { Switch } from "@/components/ui/switch"
import {
    Table,
    TableBody,
    TableCell,
    TableHead,
    TableHeader,
    TableRow,
} from "@/components/ui/table"
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group"
import {
    MAX_HISTORY_USERS,
    PARAM,
    patchSearchParams,
} from "@/lib/analytics/params"
import type { LeaderboardRow } from "@/lib/analytics/types"
import { cn } from "@/lib/utils"

import { buildColumns, DELTA_COLUMN_IDS } from "./columns"

const PAGE_SIZES = ["25", "50", "100", "125", "150", "200"]
const HIDDEN = Object.fromEntries(DELTA_COLUMN_IDS.map((id) => [id, false]))

export function LeaderboardTable({
    rows,
    slug,
    hasBaseline,
}: {
    rows: LeaderboardRow[]
    slug: string
    hasBaseline: boolean
}) {
    const searchParams = useSearchParams()
    const [sorting, setSorting] = useState<SortingState>([
        { id: "rank", desc: false }
    ])
    const [filter, setFilter] = useState("")
    const [showDropped, setShowDropped] = useState(false)
    const [deltaFormat, setDeltaFormat] = useState<DeltaFormat>("abs")
    const [rowSelection, setRowSelection] = useState<RowSelectionState>({})

    const dropped = rows.filter((r) => r.status === "dropped").length
    const data = useMemo(
        () => (showDropped ? rows : rows.filter((r) => r.status !== "dropped")),
        [rows, showDropped]
    )
    const selected = Object.keys(rowSelection).filter((k) => rowSelection[k])

    const columns = useMemo(
        () =>
            buildColumns({
                userHref: (uid) => `/${slug}/users/${uid}`,
                deltaFormat,
                hasBaseline,
            }),
        [slug, deltaFormat, hasBaseline]
    )

    // eslint-disable-next-line react-hooks/incompatible-library
    const table = useReactTable({
        data,
        columns,
        getRowId: (r) => String(r.uid),
        state: {
            sorting,
            globalFilter: filter,
            rowSelection,
            columnVisibility: HIDDEN,
        },
        onSortingChange: setSorting,
        onGlobalFilterChange: setFilter,
        onRowSelectionChange: setRowSelection,
        enableRowSelection: (row) =>
            row.getIsSelected() || selected.length < MAX_HISTORY_USERS,
        globalFilterFn: (row, _id, value: string) =>
            row.original.username.toLowerCase().includes(value.toLowerCase()),
        getCoreRowModel: getCoreRowModel(),
        getSortedRowModel: getSortedRowModel(),
        getFilteredRowModel: getFilteredRowModel(),
        getPaginationRowModel: getPaginationRowModel(),
        initialState: { pagination: { pageSize: 25 } },
    })

    const { pageIndex, pageSize } = table.getState().pagination
    const total = table.getFilteredRowModel().rows.length
    const first = total === 0 ? 0 : pageIndex * pageSize + 1
    const last = Math.min(total, (pageIndex + 1) * pageSize)
    const historyHref = `/${slug}/history${patchSearchParams(searchParams, {
        [PARAM.uids]: selected.join(","),
    })}`

    return (
        <div className="flex flex-col gap-3">
            <div className="flex flex-wrap items-center gap-1.5">
                <InputGroup className="w-full max-w-64">
                    <InputGroupAddon>
                        <SearchIcon />
                    </InputGroupAddon>
                    <InputGroupInput
                        placeholder="Search users"
                        value={filter}
                        onChange={(e) => setFilter(e.target.value)}
                        aria-label="Search users"
                    />
                </InputGroup>
                <ToggleGroup
                    variant="outline"
                    size="sm"
                    value={[deltaFormat]}
                    onValueChange={(v) =>
                        v[0] && setDeltaFormat(v[0] as DeltaFormat)
                    }
                    aria-label="Change format"
                >
                    <ToggleGroupItem value="abs">
                        <DiffIcon />
                    </ToggleGroupItem>
                    <ToggleGroupItem value="pct">
                        <PercentIcon />
                    </ToggleGroupItem>
                </ToggleGroup>
                {hasBaseline && (
                    <div className="flex items-center gap-2">
                        <Switch
                            id="show-dropped"
                            checked={showDropped}
                            onCheckedChange={setShowDropped}
                            disabled={dropped === 0}
                        />
                        <Label htmlFor="show-dropped" className="text-xs">
                            Show dropped ({dropped})
                        </Label>
                    </div>
                )}
                <div className="ml-auto flex items-center gap-2">
                    {selected.length > 0 && (
                        <span className="text-xs text-muted-foreground">
                            {selected.length}/{MAX_HISTORY_USERS} selected
                        </span>
                    )}
                    <Button
                        size="sm"
                        variant={selected.length > 0 ? "default" : "outline"}
                        disabled={selected.length === 0}
                        nativeButton={false}
                        render={<Link href={historyHref} />}
                    >
                        <CalendarFoldIcon /> Compare history
                    </Button>
                </div>
            </div>

            <div className="border [&_[data-slot=table-container]]:overflow-y-hidden">
                <Table>
                    <TableHeader className="bg-muted/40">
                        {table.getHeaderGroups().map((hg) => (
                            <TableRow
                                key={hg.id}
                                className="hover:bg-transparent"
                            >
                                {hg.headers.map((h) => (
                                    <TableHead
                                        key={h.id}
                                        className={cn(
                                            h.column.id === "select" && "w-8",
                                            h.column.columnDef.meta?.align ===
                                                "right" && "text-right"
                                        )}
                                    >
                                        {h.isPlaceholder
                                            ? null
                                            : flexRender(
                                                  h.column.columnDef.header,
                                                  h.getContext()
                                              )}
                                    </TableHead>
                                ))}
                            </TableRow>
                        ))}
                    </TableHeader>
                    <TableBody>
                        {table.getRowModel().rows.length ? (
                            table.getRowModel().rows.map((row) => (
                                <TableRow
                                    key={row.id}
                                    data-state={
                                        row.getIsSelected() && "selected"
                                    }
                                    className={cn(
                                        row.original.status === "dropped" &&
                                            "opacity-60"
                                    )}
                                >
                                    {row.getVisibleCells().map((cell) => (
                                        <TableCell
                                            key={cell.id}
                                            className={cn(
                                                "py-1.5",
                                                hasBaseline && "align-top",
                                                cell.column.columnDef.meta
                                                    ?.align === "right" &&
                                                    "text-right"
                                            )}
                                        >
                                            {flexRender(
                                                cell.column.columnDef.cell,
                                                cell.getContext()
                                            )}
                                        </TableCell>
                                    ))}
                                </TableRow>
                            ))
                        ) : (
                            <TableRow>
                                <TableCell
                                    colSpan={
                                        table.getVisibleLeafColumns().length
                                    }
                                    className="h-24 text-center text-muted-foreground"
                                >
                                    {filter
                                        ? `No users match “${filter}”.`
                                        : "No users in this snapshot."}
                                </TableCell>
                            </TableRow>
                        )}
                    </TableBody>
                </Table>
            </div>

            <div className="flex flex-wrap items-center justify-between gap-3 text-xs text-muted-foreground">
                <span className="tabular-nums">
                    {first}-{last} of {total} users
                </span>
                <div className="flex items-center gap-2">
                    <span>Rows</span>
                    <Select
                        value={String(pageSize)}
                        onValueChange={(v) => v && table.setPageSize(Number(v))}
                    >
                        <SelectTrigger
                            size="sm"
                            className="w-18"
                            aria-label="Rows per page"
                        >
                            <SelectValue />
                        </SelectTrigger>
                        <SelectContent>
                            {PAGE_SIZES.map((s) => (
                                <SelectItem key={s} value={s}>
                                    {s}
                                </SelectItem>
                            ))}
                        </SelectContent>
                    </Select>
                    <Button
                        variant="outline"
                        size="icon-sm"
                        onClick={() => table.previousPage()}
                        disabled={!table.getCanPreviousPage()}
                        aria-label="Previous page"
                    >
                        <ChevronLeftIcon />
                    </Button>
                    <Button
                        variant="outline"
                        size="icon-sm"
                        onClick={() => table.nextPage()}
                        disabled={!table.getCanNextPage()}
                        aria-label="Next page"
                    >
                        <ChevronRightIcon />
                    </Button>
                </div>
            </div>
        </div>
    )
}
