"use client"

import { LoaderCircleIcon } from "lucide-react"

import { ComparisonSelect } from "@/components/analytics/comparison-select"
import { MetricSelect } from "@/components/analytics/metric-select"
import { RangePicker } from "@/components/analytics/range-picker"
import { useAnalyticsParams } from "@/hooks/use-analytics-params"
import type { ToolbarState } from "@/lib/analytics/page"
import type { Metric } from "@/lib/analytics/types"

/** The filter row shared by every analytics view. */
export function AnalyticsToolbar({
    state,
    compare = true,
    metric = false,
    children,
}: {
    state: ToolbarState
    compare?: boolean
    metric?: boolean
    children?: React.ReactNode
}) {
    const { isPending } = useAnalyticsParams()
    return (
        <div className="flex flex-wrap items-center gap-2">
            <RangePicker state={state} />
            {compare && (
                <ComparisonSelect
                    leaderboard={state.leaderboard}
                    value={state.compare}
                />
            )}
            {metric && <MetricSelect value={state.metric as Metric} />}
            {children}
            <LoaderCircleIcon
                aria-hidden
                className={`ml-1 size-4 animate-spin text-muted-foreground transition-opacity ${isPending ? "opacity-100" : "opacity-0"}`}
            />
        </div>
    )
}
