"use client"

import { ErrorState } from "@/components/analytics/states"
import { Button } from "@/components/ui/button"

export default function Error({
    error,
    reset,
}: {
    error: Error & { digest?: string }
    reset: () => void
}) {
    return (
        <div>
            <ErrorState message={error.message || "Something went wrong."}>
                <Button variant="outline" size="sm" onClick={reset}>
                    Try again
                </Button>
            </ErrorState>
        </div>
    )
}
