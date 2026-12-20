import { ArrowRightCircleIcon, InfoIcon, TriangleAlertIcon } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import {
    Tooltip,
    TooltipContent,
    TooltipTrigger,
} from "@/components/ui/tooltip"
import { comparisonLabel, formatInstant } from "@/lib/analytics/range"
import type {
    Comparison,
    LeaderboardContext,
    ResolvedPair,
} from "@/lib/analytics/types"

/** States exactly which two scrapes the numbers on the page compare. */
export function PairBanner({
    pair,
    compare,
    leaderboard,
}: {
    pair: ResolvedPair
    compare: Comparison
    leaderboard: LeaderboardContext
}) {
    return (
        <div className="flex flex-wrap items-center gap-x-3 gap-y-1.5 text-xs text-muted-foreground">
            {pair.prevAt ? (
                <span>
                    {comparisonLabel(compare, leaderboard)}{" "}
                    <time
                        className="font-medium text-foreground tabular-nums"
                        dateTime={pair.prevAt}
                    >
                        {formatInstant(pair.prevAt)} ET
                    </time>
                </span>
            ) : (
                <Badge variant="outline" className="gap-1">
                    <InfoIcon /> No earlier scrape to compare with
                </Badge>
            )}

            <ArrowRightCircleIcon className="size-4" />

            <span>
                Snapshot{" "}
                <time
                    className="font-medium text-foreground tabular-nums"
                    dateTime={pair.currAt}
                >
                    {formatInstant(pair.currAt)} ET
                </time>
            </span>


            {pair.fallback && (
                <Tooltip>
                    <TooltipTrigger
                        render={
                            <Badge
                                variant="outline"
                                className="gap-1 border-amber-500/50 text-amber-700 dark:text-amber-400"
                            />
                        }
                    >
                        <TriangleAlertIcon /> Earliest available baseline
                    </TooltipTrigger>
                    <TooltipContent className="max-w-64">
                        No scrape existed at the requested point
                        {leaderboard.kind === "monthly" && " in this month"}, so
                        the earliest scrape in scope is used instead.
                    </TooltipContent>
                </Tooltip>
            )}
        </div>
    )
}
