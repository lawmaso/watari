import {
    Card,
    CardAction,
    CardContent,
    CardDescription,
    CardHeader,
    CardTitle,
} from "@/components/ui/card"
import { cn } from "@/lib/utils"

export function ChartCard({
    title,
    description,
    action,
    className,
    children,
}: {
    title: React.ReactNode
    description?: React.ReactNode
    action?: React.ReactNode
    className?: string
    children: React.ReactNode
}) {
    return (
        <Card className={cn("min-w-0", className)}>
            <CardHeader>
                <CardTitle className="font-medium">{title}</CardTitle>
                {description && (
                    <CardDescription>{description}</CardDescription>
                )}
                {action && <CardAction>{action}</CardAction>}
            </CardHeader>
            <CardContent>{children}</CardContent>
        </Card>
    )
}

export function ChartEmpty({ children }: { children: React.ReactNode }) {
    return (
        <div className="flex h-64 items-center justify-center border border-dashed text-xs text-muted-foreground">
            {children}
        </div>
    )
}
