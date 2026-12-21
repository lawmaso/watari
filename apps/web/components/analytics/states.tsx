import {
    ArrowLeftIcon,
    CircleAlertIcon,
    FileDatabaseIcon,
    SearchXIcon,
} from "lucide-react"
import Link from "next/link"

import { Button } from "@/components/ui/button"
import {
    Empty,
    EmptyContent,
    EmptyDescription,
    EmptyHeader,
    EmptyMedia,
    EmptyTitle,
} from "@/components/ui/empty"

export function NoData({
    title = "No scrapes found",
    description = "No data has been scraped for this range (yet?)",
    children,
}: {
    title?: string
    description?: string,
    children?: React.ReactNode
}) {
    return (
        <Empty className="border border-solid">
            <EmptyHeader>
                <EmptyMedia variant="icon">
                    <FileDatabaseIcon />
                </EmptyMedia>
                <EmptyTitle>{title}</EmptyTitle>
                <EmptyDescription>{description}</EmptyDescription>
            </EmptyHeader>
            {children && <EmptyContent>{children}</EmptyContent>}
        </Empty>
    )
}

export function ErrorState({
    message,
    children,
}: {
    message: string
    children?: React.ReactNode
}) {
    return (
        <Empty className="border border-solid">
            <EmptyHeader>
                <EmptyMedia variant="icon">
                    <CircleAlertIcon />
                </EmptyMedia>
                <EmptyTitle>Couldn&apos;t load analytics</EmptyTitle>
                <EmptyDescription>{message}</EmptyDescription>
            </EmptyHeader>
            {children && <EmptyContent>{children}</EmptyContent>}
        </Empty>
    )
}

export function PageHeader({
    title,
    description,
    children,
}: {
    title: React.ReactNode
    description?: React.ReactNode
    children?: React.ReactNode
}) {
    return (
        <div className="flex flex-col gap-3 lg:flex-row lg:items-start lg:justify-between lg:gap-6">
            <div className="flex min-w-0 flex-col gap-1 lg:max-w-sm lg:shrink-0">
                <h1 className="text-lg font-semibold tracking-tight">
                    {title}
                </h1>
                {description && (
                    <p className="text-sm text-pretty text-muted-foreground">
                        {description}
                    </p>
                )}
            </div>
            {children}
        </div>
    )
}

export function NotFoundState({ href }: { href: string }) {
    return (
        <Empty className="border border-solid">
            <EmptyHeader>
                <EmptyMedia variant="icon">
                    <SearchXIcon />
                </EmptyMedia>
                <EmptyTitle>Not found</EmptyTitle>
                <EmptyDescription>
                    This leaderboard, user or page doesn&apos;t exist.
                </EmptyDescription>
            </EmptyHeader>
            <EmptyContent>
                <Button
                    variant="outline"
                    size="sm"
                    nativeButton={false}
                    render={<Link href={href} />}
                >
                    <ArrowLeftIcon /> Back to leaderboard
                </Button>
            </EmptyContent>
        </Empty>
    )
}
