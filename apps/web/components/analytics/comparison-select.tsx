"use client"

import { GitCompareArrowsIcon } from "lucide-react"

import {
    Select,
    SelectContent,
    SelectGroup,
    SelectItem,
    SelectLabel,
    SelectTrigger,
    SelectValue,
} from "@/components/ui/select"
import { useAnalyticsParams } from "@/hooks/use-analytics-params"
import { PARAM, parseComparison } from "@/lib/analytics/params"
import { comparisonLabel } from "@/lib/analytics/range"
import {
    COMPARISON_MODES,
    type LeaderboardContext,
} from "@/lib/analytics/types"

export function ComparisonSelect({
    leaderboard,
    value,
}: {
    leaderboard: LeaderboardContext
    value: string
}) {
    const { setParams } = useAnalyticsParams()
    const items: Record<string, string> = Object.fromEntries(
        COMPARISON_MODES.map((m) => [
            m,
            comparisonLabel({ vs: m }, leaderboard),
        ])
    )
    const current = parseComparison(value)
    if (current.vs === "at")
        items[value] = comparisonLabel(current, leaderboard)

    return (
        <Select
            value={value}
            items={items}
            onValueChange={(v) => v && setParams({ [PARAM.vs]: v as string })}
        >
            <SelectTrigger
                size="sm"
                className="min-w-44"
                aria-label="Compare with"
            >
                <GitCompareArrowsIcon className="text-muted-foreground" />
                <span className="text-muted-foreground">vs</span>
                <SelectValue />
            </SelectTrigger>
            <SelectContent>
                <SelectGroup>
                    <SelectLabel>
                        Compare with
                        {leaderboard.kind === "monthly" && " (same month)"}
                    </SelectLabel>
                    {Object.entries(items).map(([k, label]) => (
                        <SelectItem key={k} value={k}>
                            {label}
                        </SelectItem>
                    ))}
                </SelectGroup>
            </SelectContent>
        </Select>
    )
}
