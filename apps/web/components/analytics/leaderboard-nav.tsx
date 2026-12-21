"use client"

import { ChartBellCurveIcon, CalendarFoldIcon, ListSortAscending } from "lucide-react"
import Link from "next/link"
import { usePathname, useSearchParams } from "next/navigation"
import { Button } from "@/components/ui/button"
import { cn } from "@/lib/utils"

const TABS = [
    { href: "", label: "Leaderboard", icon: ListSortAscending },
    { href: "/charts", label: "Charts", icon: ChartBellCurveIcon },
    { href: "/history", label: "History", icon: CalendarFoldIcon },
] as const

export function LeaderboardNav({
    slug,
    className,
}: {
    slug: string
    className?: string
}) {
    const pathname = usePathname()
    const search = useSearchParams().toString()
    return (
        <nav
            className={cn("flex items-center gap-1", className)}
            aria-label="Views"
        >
            {TABS.map(({ href, label, icon: Icon }) => {
                const path = `/${slug}${href}`
                const active = pathname === path
                return (
                    <Button
                        key={href}
                        variant={active ? "secondary" : "ghost"}
                        size="sm"
                        nativeButton={false}
                        render={
                            <Link
                                href={`${path}${search ? `?${search}` : ""}`}
                                aria-current={active ? "page" : undefined}
                                scroll={false}
                            />
                        }
                    >
                        <Icon />
                        {label}
                    </Button>
                )
            })}
        </nav>
    )
}
