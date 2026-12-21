import { NotFoundState } from "@/components/analytics/states"

export default function NotFound() {
    return (
        <main className="mx-auto flex min-h-svh max-w-7xl items-center px-4 py-10">
            <NotFoundState href="/global" />
        </main>
    )
}
