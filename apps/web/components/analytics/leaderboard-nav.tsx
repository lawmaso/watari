"use client"

import { ChartColumnIcon, HistoryIcon, TableIcon } from "lucide-react"
import Link from "next/link"
import { usePathname, useSearchParams } from "next/navigation"

import { Button } from "@/components/ui/button"

const TABS = [
    { href: "", label: "Leaderboard", icon: TableIcon },
    { href: "/charts", label: "Charts", icon: ChartColumnIcon },
    { href: "/history", label: "History", icon: HistoryIcon },
] as const

export function LeaderboardNav({ slug }: { slug: string }) {
    const pathname = usePathname()
    const search = useSearchParams().toString()
    return (
        <nav className="flex items-center gap-1" aria-label="Views">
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
