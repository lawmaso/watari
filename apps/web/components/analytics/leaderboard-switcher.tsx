"use client"

import { usePathname } from "next/navigation"

import {
    Select,
    SelectContent,
    SelectGroup,
    SelectItem,
    SelectLabel,
    SelectSeparator,
    SelectTrigger,
    SelectValue,
} from "@/components/ui/select"
import { useAnalyticsParams } from "@/hooks/use-analytics-params"
import { leaderboardSlug, PARAM, parseComparison } from "@/lib/analytics/params"
import { formatPeriod, periodSlug } from "@/lib/analytics/range"
import type { LeaderboardContext, Period } from "@/lib/analytics/types"

export function LeaderboardSwitcher({
    leaderboard,
    periods,
}: {
    leaderboard: LeaderboardContext
    /** Months with scrapes, newest first. */
    periods: Period[]
}) {
    const pathname = usePathname()
    const { navigate, get } = useAnalyticsParams()

    const current = leaderboardSlug(leaderboard)
    const months =
        leaderboard.kind === "monthly" && !periods.includes(leaderboard.period)
            ? [leaderboard.period, ...periods]
            : periods
    const items: Record<string, string> = {
        global: "Global",
        ...Object.fromEntries(
            months.map((p) => [periodSlug(p), formatPeriod(p)])
        ),
    }

    const onChange = (slug: string) => {
        if (slug === current) return
        const rest = pathname.split("/").slice(2).join("/")
        // ranges and fixed instants belong to the old scope; presets are re-validated on parse
        const range = get(PARAM.range)
        navigate(`/${slug}${rest ? `/${rest}` : ""}`, {
            [PARAM.range]: range?.includes("..") ? null : undefined,
            [PARAM.vs]:
                parseComparison(get(PARAM.vs)).vs === "at" ? null : undefined,
        })
    }

    return (
        <Select
            value={current}
            items={items}
            onValueChange={(v) => v && onChange(v as string)}
        >
            <SelectTrigger
                className="min-w-44 font-medium"
                aria-label="Leaderboard"
            >
                <SelectValue />
            </SelectTrigger>
            <SelectContent>
                <SelectItem value="global">Global</SelectItem>
                <SelectSeparator />
                <SelectGroup>
                    <SelectLabel>Monthly</SelectLabel>
                    {months.map((p) => (
                        <SelectItem key={p} value={periodSlug(p)}>
                            {formatPeriod(p)}
                        </SelectItem>
                    ))}
                </SelectGroup>
            </SelectContent>
        </Select>
    )
}
