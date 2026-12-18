import type { Metadata } from "next"
import { IBM_Plex_Mono } from "next/font/google"
import { ThemeProvider } from "@/components/theme-provider"
import { TooltipProvider } from "@/components/ui/tooltip"
import { cn } from "@/lib/utils"
import "./globals.css"

const plexMono = IBM_Plex_Mono({ subsets: ["latin"], weight: "400" })

export const metadata: Metadata = {
    title: { default: "Watari", template: "%s · Watari" },
    description: "Live leaderboard analytics",
}

export default function RootLayout({
    children,
}: Readonly<{
    children: React.ReactNode
}>) {
    return (
        <html
            lang="en"
            suppressHydrationWarning
            className={cn("antialiased", plexMono.className)}
        >
            <body>
                <ThemeProvider>
                    <TooltipProvider>{children}</TooltipProvider>
                </ThemeProvider>
            </body>
        </html>
    )
}
