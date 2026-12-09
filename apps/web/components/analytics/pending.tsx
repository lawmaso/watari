"use client"

import { usePathname, useRouter, useSearchParams } from "next/navigation"
import { createContext, useContext, useTransition } from "react"

import { patchSearchParams } from "@/lib/analytics/params"
import { cn } from "@/lib/utils"

type Patch = Record<string, string | null | undefined>

interface AnalyticsNavigation {
    isPending: boolean
    /** Updates search params on the current page; `null` removes a key. */
    setParams: (patch: Patch) => void
    /** Navigates to another path, keeping (and patching) search params. */
    navigate: (pathname: string, patch?: Patch) => void
}

const Ctx = createContext<AnalyticsNavigation | null>(null)

/**
 * Owns the transition for every analytics URL change, so any control can
 * update the URL while the content shows one shared pending state.
 */
export function AnalyticsNavigationProvider({
    children,
}: {
    children: React.ReactNode
}) {
    const router = useRouter()
    const pathname = usePathname()
    const searchParams = useSearchParams()
    const [isPending, startTransition] = useTransition()

    const navigate = (path: string, patch: Patch = {}) =>
        startTransition(() =>
            router.push(`${path}${patchSearchParams(searchParams, patch)}`, {
                scroll: false,
            })
        )

    return (
        <Ctx.Provider
            value={{
                isPending,
                setParams: (patch) => navigate(pathname, patch),
                navigate,
            }}
        >
            {children}
        </Ctx.Provider>
    )
}

export function useAnalyticsNavigation() {
    const ctx = useContext(Ctx)
    if (!ctx) {
        throw new Error(
            "useAnalyticsNavigation must be used inside AnalyticsNavigationProvider"
        )
    }
    return ctx
}

/** Dims its children while an analytics navigation is in flight. */
export function PendingContent({
    children,
    className,
}: {
    children: React.ReactNode
    className?: string
}) {
    const { isPending } = useAnalyticsNavigation()
    return (
        <div
            aria-busy={isPending}
            className={cn(
                "transition-opacity duration-200",
                isPending && "pointer-events-none opacity-60",
                className
            )}
        >
            {children}
        </div>
    )
}
