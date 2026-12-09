"use client"

import { CalendarRangeIcon } from "lucide-react"
import { useState } from "react"
import type { DateRange as DayRange } from "react-day-picker"

import { Button } from "@/components/ui/button"
import { Calendar } from "@/components/ui/calendar"
import {
    Popover,
    PopoverContent,
    PopoverTrigger,
} from "@/components/ui/popover"
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group"
import {
    Tooltip,
    TooltipContent,
    TooltipTrigger,
} from "@/components/ui/tooltip"
import { useAnalyticsParams } from "@/hooks/use-analytics-params"
import { PARAM } from "@/lib/analytics/params"
import {
    etDay,
    formatRange,
    presetLabel,
    presetsFor,
} from "@/lib/analytics/range"
import type { RangePreset } from "@/lib/analytics/types"
import type { ToolbarState } from "@/lib/analytics/page"

const SHORT: Record<RangePreset, string> = {
    "24h": "24h",
    "7d": "7d",
    "30d": "30d",
    "90d": "90d",
    period: "Month",
    all: "All",
}

/** `YYYY-MM-DD` ↔ a local Date for the calendar (calendar days, no timezone math). */
const toLocal = (day: string) => {
    const [y, m, d] = day.split("-").map(Number)
    return new Date(y, m - 1, d)
}
const fromLocal = (d: Date) =>
    `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`

export function RangePicker({ state }: { state: ToolbarState }) {
    const { setParams } = useAnalyticsParams()
    const presets = presetsFor(state.leaderboard)
    const isCustom = !presets.includes(state.range as RangePreset)
    const window = { from: new Date(state.from), to: new Date(state.to) }

    const selected: DayRange = {
        from: toLocal(etDay(window.from)),
        to: toLocal(etDay(new Date(window.to.getTime() - 1))),
    }
    const [open, setOpen] = useState(false)
    const [draft, setDraft] = useState<DayRange | undefined>(selected)

    const apply = () => {
        if (!draft?.from) return
        const from = fromLocal(draft.from)
        const to = fromLocal(draft.to ?? draft.from)
        setParams({ [PARAM.range]: `${from}..${to}` })
        setOpen(false)
    }

    return (
        <div className="flex items-center gap-2">
            <ToggleGroup
                variant="outline"
                size="sm"
                value={isCustom ? [] : [state.range]}
                onValueChange={(v) => {
                    if (v[0]) setParams({ [PARAM.range]: v[0] as string })
                }}
                aria-label="Date range"
            >
                {presets.map((p) => (
                    <Tooltip key={p}>
                        <TooltipTrigger
                            render={
                                <ToggleGroupItem
                                    value={p}
                                    className="px-2.5 font-mono"
                                />
                            }
                        >
                            {SHORT[p]}
                        </TooltipTrigger>
                        <TooltipContent>
                            {presetLabel(p, state.leaderboard)}
                        </TooltipContent>
                    </Tooltip>
                ))}
            </ToggleGroup>
            <Popover
                open={open}
                onOpenChange={(o) => {
                    setOpen(o)
                    if (o) setDraft(selected)
                }}
            >
                <PopoverTrigger
                    render={
                        <Button
                            variant={isCustom ? "secondary" : "outline"}
                            size="sm"
                        />
                    }
                >
                    <CalendarRangeIcon />
                    <span className="hidden tabular-nums sm:inline">
                        {formatRange(window)}
                    </span>
                    <span className="sm:hidden">Custom</span>
                </PopoverTrigger>
                <PopoverContent align="end" className="w-auto p-0">
                    <Calendar
                        mode="range"
                        selected={draft}
                        onSelect={setDraft}
                        numberOfMonths={
                            state.leaderboard.kind === "monthly" ? 1 : 2
                        }
                        defaultMonth={selected.from}
                        startMonth={toLocal(state.minDay)}
                        endMonth={toLocal(state.maxDay)}
                        disabled={[
                            { before: toLocal(state.minDay) },
                            { after: toLocal(state.maxDay) },
                        ]}
                    />
                    <div className="flex items-center justify-between gap-4 border-t p-3">
                        <p className="text-xs text-muted-foreground">
                            Days in ET, both inclusive
                        </p>
                        <Button
                            size="sm"
                            onClick={apply}
                            disabled={!draft?.from}
                        >
                            Apply
                        </Button>
                    </div>
                </PopoverContent>
            </Popover>
        </div>
    )
}
