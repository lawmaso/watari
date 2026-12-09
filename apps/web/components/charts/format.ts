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
