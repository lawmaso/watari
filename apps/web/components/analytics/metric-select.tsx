"use client"

import {
    Select,
    SelectContent,
    SelectItem,
    SelectTrigger,
    SelectValue,
} from "@/components/ui/select"
import { useAnalyticsParams } from "@/hooks/use-analytics-params"
import { METRIC_META } from "@/lib/analytics/metrics"
import { PARAM } from "@/lib/analytics/params"
import { METRICS, type Metric } from "@/lib/analytics/types"
import { cn } from "@/lib/utils"

const ITEMS = Object.fromEntries(METRICS.map((m) => [m, METRIC_META[m].label]))

export function MetricSelect({
    value,
    param = PARAM.metric,
    label = "Metric",
    exclude = [],
    className,
}: {
    value: Metric
    param?: string
    label?: string
    exclude?: Metric[]
    className?: string
}) {
    const { setParams } = useAnalyticsParams()
    return (
        <Select
            value={value}
            items={ITEMS}
            onValueChange={(v) => v && setParams({ [param]: v as string })}
        >
            <SelectTrigger
                size="sm"
                className={cn("min-w-40", className)}
                aria-label={label}
            >
                <span className="text-muted-foreground">{label}</span>
                <SelectValue />
            </SelectTrigger>
            <SelectContent>
                {METRICS.filter((m) => !exclude.includes(m)).map((m) => (
                    <SelectItem key={m} value={m}>
                        {METRIC_META[m].label}
                    </SelectItem>
                ))}
            </SelectContent>
        </Select>
    )
}
