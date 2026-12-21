"use client"

import { usePathname } from "next/navigation"

import { NotFoundState } from "@/components/analytics/states"

/** Bad user ids land here, inside the header; bad slugs fall through to the root page */
export default function NotFound() {
    const slug = usePathname().split("/")[1]
    return <NotFoundState href={slug ? `/${slug}` : "/global"} />
}
