"use client"

import { ComparisonSelect } from "@/components/analytics/comparison-select"
import { MetricSelect } from "@/components/analytics/metric-select"
import { RangePicker } from "@/components/analytics/range-picker"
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
    return (
        <div className="flex flex-wrap items-center gap-2 lg:justify-end">
            <RangePicker state={state} />
            {compare && (
                <ComparisonSelect
                    leaderboard={state.leaderboard}
                    value={state.compare}
                />
            )}
            {metric && <MetricSelect value={state.metric as Metric} />}
            {children}
        </div>
    )
}
