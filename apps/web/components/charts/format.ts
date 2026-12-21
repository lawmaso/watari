import { formatInstant } from "@/lib/analytics/range"

const DAY = 86_400_000

/** Tick format for time buckets: hours for short windows, days otherwise. */
export function timeTickFormat(from: string, to: string) {
    const span = Date.parse(to) - Date.parse(from)
    const pattern = span <= 4 * DAY ? "MMM d HH:mm" : "MMM d"
    return (iso: string) => formatInstant(iso, pattern)
}

export const compact = new Intl.NumberFormat("en-US", {
    notation: "compact",
    maximumFractionDigits: 1,
})

/** Compact axis ticks with enough digits that close ticks stay distinct (16.65M, not 16.7M twice) */
export const compactTick = new Intl.NumberFormat("en-US", {
    notation: "compact",
    maximumSignificantDigits: 4,
})
