import { Skeleton } from "@/components/ui/skeleton"

export default function Loading() {
    return (
        <div className="flex flex-col gap-6" aria-busy="true">
            <div className="flex flex-col gap-3 lg:flex-row lg:justify-between">
                <Skeleton className="h-7 w-56" />
                <Skeleton className="h-7 w-full max-w-xl" />
            </div>
            <Skeleton className="h-4 w-full max-w-md" />
            <div className="grid grid-cols-2 gap-4 lg:grid-cols-4">
                {Array.from({ length: 4 }, (_, i) => (
                    <Skeleton key={i} className="h-24" />
                ))}
            </div>
            <Skeleton className="h-96" />
        </div>
    )
}
