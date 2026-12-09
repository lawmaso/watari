import { CircleAlertIcon, DatabaseIcon } from "lucide-react"

import {
    Empty,
    EmptyContent,
    EmptyDescription,
    EmptyHeader,
    EmptyMedia,
    EmptyTitle,
} from "@/components/ui/empty"

export function NoData({
    title = "No scrapes yet",
    description = "There is no leaderboard data in this range yet. Scrapes run hourly.",
    children,
}: {
    title?: string
    description?: React.ReactNode
    children?: React.ReactNode
}) {
    return (
        <Empty className="border border-dashed">
            <EmptyHeader>
                <EmptyMedia variant="icon">
                    <DatabaseIcon />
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
        <Empty className="border border-dashed">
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
        <div className="flex flex-col gap-4">
            <div className="flex flex-col gap-1">
                <h1 className="text-lg font-semibold tracking-tight">
                    {title}
                </h1>
                {description && (
                    <p className="text-sm text-muted-foreground">
                        {description}
                    </p>
                )}
            </div>
            {children}
        </div>
    )
}
