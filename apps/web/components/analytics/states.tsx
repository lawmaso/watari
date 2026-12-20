import { CircleAlertIcon, FileDatabaseIcon } from "lucide-react"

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
        <div className="flex justify-between gap-4">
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
