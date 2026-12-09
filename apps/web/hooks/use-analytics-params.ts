"use client"

import { useSearchParams } from "next/navigation"

import { useAnalyticsNavigation } from "@/components/analytics/pending"

/** Reads and writes the analytics state held in the URL. */
export function useAnalyticsParams() {
    const searchParams = useSearchParams()
    const { setParams, navigate, isPending } = useAnalyticsNavigation()
    return {
        get: (key: string) => searchParams.get(key),
        setParams,
        navigate,
        isPending,
    }
}
