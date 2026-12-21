import { Button } from "@/components/ui/button"
import {
    Tooltip,
    TooltipContent,
    TooltipTrigger,
} from "@/components/ui/tooltip"
import { cn } from "@/lib/utils"

/** Whether the leaderboard is still being scraped (and auto-refreshing) or closed */
export function LiveStatus({
    live,
    refreshMinutes,
}: {
    live: boolean
    refreshMinutes: number
}) {
    return (
        <Tooltip>
            <TooltipTrigger
                render={
                    <Button
                        variant="ghost"
                        size="sm"
                        className="gap-2 text-muted-foreground"
                    />
                }
            >
                <span className="relative flex size-2">
                    {live && (
                        <span className="absolute inline-flex size-full animate-ping rounded-full bg-trend-up opacity-60" />
                    )}
                    <span
                        className={cn(
                            "relative inline-flex size-2 rounded-full",
                            live ? "bg-trend-up" : "bg-muted-foreground/60"
                        )}
                    />
                </span>
                {live ? "Live" : "Final"}
            </TooltipTrigger>
            <TooltipContent>
                {live
                    ? `Scraping in progress · refreshes every ${refreshMinutes} min`
                    : "Scraping is complete"}
            </TooltipContent>
        </Tooltip>
    )
}
