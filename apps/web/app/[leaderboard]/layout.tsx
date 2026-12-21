import { FolderClosedIcon, HatGlassesIcon, InfoIcon } from "lucide-react"
import Link from "next/link"
import { notFound } from "next/navigation"

import { AutoRefresh } from "@/components/analytics/auto-refresh"
import { LeaderboardNav } from "@/components/analytics/leaderboard-nav"
import { LeaderboardSwitcher } from "@/components/analytics/leaderboard-switcher"
import {
    AnalyticsNavigationProvider,
    PendingContent,
} from "@/components/analytics/pending"
import { Separator } from "@/components/ui/separator"
import { leaderboardSlug, parseLeaderboardSlug } from "@/lib/analytics/params"
import { listPeriods } from "@/lib/analytics/queries"
import { periodOf } from "@/lib/analytics/range"
import type { Period } from "@/lib/analytics/types"
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip"
import { Button } from "@/components/ui/button"

const REFRESH_MINUTES = 5

export default async function LeaderboardLayout({
    children,
    params,
}: {
    children: React.ReactNode
    params: Promise<{ leaderboard: string }>
}) {
    const leaderboard = parseLeaderboardSlug((await params).leaderboard)
    if (!leaderboard) notFound()

    const periods = (await listPeriods())
        .map((p) => p.period)
        .filter((p): p is Period => p !== null)
    const live =
        leaderboard.kind === "global" ||
        leaderboard.period === periodOf(new Date())

    return (
        <AnalyticsNavigationProvider>
            <div className="min-h-svh">
                <header className="sticky top-0 z-30 border-b bg-background/85 backdrop-blur">
                    <div className="mx-auto flex max-w-7xl flex-wrap items-center gap-x-4 gap-y-2 px-4 py-2.5">
                        <Link
                            href="/global"
                            aria-label="Watari home"
                            className="flex items-center gap-2 text-sm font-semibold"
                        >
                            <span className="flex size-7 items-center justify-center bg-primary text-primary-foreground">
                                <HatGlassesIcon className="size-4" />
                            </span>
                            <span className="hidden sm:inline">Watari</span>
                        </Link>
                        <Separator orientation="vertical" />
                        <LeaderboardSwitcher
                            leaderboard={leaderboard}
                            periods={periods}
                        />

                        {/* first row on mobile, far right from md up */}
                        <div className="ml-auto flex items-center gap-1 md:order-last">
                            <Tooltip>
                                <TooltipTrigger render={
                                    <Button variant="outline" size="icon-sm" className={live ? "animate-pulse" : ""}>
                                        {live ? <InfoIcon /> : <FolderClosedIcon />}
                                    </Button>
                                }/>
                                <TooltipContent>
                                    {live ? (
                                        <p>Scraping in progress</p>
                                    ) : (
                                        <p>Scraping is complete</p>
                                    )}
                                </TooltipContent>
                            </Tooltip>
                        </div>

                        <LeaderboardNav
                            slug={leaderboardSlug(leaderboard)}
                            className="w-full md:w-auto"
                        />
                    </div>
                </header>
                <main className="mx-auto flex max-w-7xl flex-col gap-6 px-4 py-6">
                    <PendingContent className="flex flex-col gap-6">
                        {children}
                    </PendingContent>
                </main>
            </div>
            {live && <AutoRefresh every={REFRESH_MINUTES * 60_000} />}
        </AnalyticsNavigationProvider>
    )
}
