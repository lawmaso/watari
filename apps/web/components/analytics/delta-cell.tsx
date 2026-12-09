import { ArrowDownIcon, ArrowUpIcon, MinusIcon } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import { METRIC_META } from "@/lib/analytics/metrics"
import type { Delta, Metric } from "@/lib/analytics/types"
import { cn } from "@/lib/utils"

export type DeltaFormat = "abs" | "pct"

const pctFormat = new Intl.NumberFormat("en-US", {
    maximumFractionDigits: 1,
    signDisplay: "always",
})

/**
 * A change in a metric. Colour follows whether the change is good for the
 * metric (rank and time improve downwards); the arrow follows the number.
 * For rank, the arrow shows movement up or down the leaderboard instead.
 */
export function DeltaCell({
    metric,
    delta,
    format = "abs",
    hideFlat = false,
    className,
}: {
    metric: Metric
    delta: Delta
    format?: DeltaFormat
    /** Render nothing for an unchanged value (dense tables). */
    hideFlat?: boolean
    className?: string
}) {
    if (delta.kind === "no_baseline") {
        return <span className={cn("text-muted-foreground", className)}>—</span>
    }
    if (delta.kind === "new" || delta.kind === "dropped") {
        return (
            <Badge
                variant={delta.kind === "new" ? "secondary" : "outline"}
                className={cn("h-4 px-1 text-[10px] uppercase", className)}
            >
                {delta.kind}
            </Badge>
        )
    }

    const tone =
        delta.trend === "better"
            ? "text-trend-up"
            : delta.trend === "worse"
              ? "text-trend-down"
              : "text-muted-foreground"

    if (delta.trend === "flat") {
        return hideFlat ? null : (
            <span
                className={cn(
                    "inline-flex items-center gap-0.5",
                    tone,
                    className
                )}
            >
                <MinusIcon className="size-3" aria-label="unchanged" />
            </span>
        )
    }

    const isRank = metric === "rank"
    const up = isRank ? delta.trend === "better" : delta.abs > 0
    const Icon = up ? ArrowUpIcon : ArrowDownIcon
    const text =
        format === "pct" && !isRank
            ? delta.pct === null
                ? "from 0"
                : `${pctFormat.format(delta.pct)}%`
            : isRank
              ? String(Math.abs(delta.abs))
              : METRIC_META[metric].formatDelta(delta.abs)

    return (
        <span
            className={cn(
                "inline-flex items-center gap-0.5 font-medium tabular-nums",
                tone,
                className
            )}
        >
            <Icon className="size-3" aria-label={up ? "up" : "down"} />
            {text}
        </span>
    )
}
