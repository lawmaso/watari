"use client"

import { MoonIcon, SunIcon } from "lucide-react"
import { useTheme } from "next-themes"

import { Button } from "@/components/ui/button"
import {
    Tooltip,
    TooltipContent,
    TooltipTrigger,
} from "@/components/ui/tooltip"

/** Flips between light and dark; the icon follows the `.dark` class, so it never mismatches on hydration */
export function ThemeToggle() {
    const { resolvedTheme, setTheme } = useTheme()
    return (
        <Tooltip>
            <TooltipTrigger
                render={
                    <Button
                        variant="ghost"
                        size="icon-sm"
                        aria-label="Toggle theme"
                        onClick={() =>
                            setTheme(
                                resolvedTheme === "dark" ? "light" : "dark"
                            )
                        }
                    />
                }
            >
                <SunIcon className="hidden dark:block" />
                <MoonIcon className="dark:hidden" />
            </TooltipTrigger>
            <TooltipContent>
                Toggle theme{" "}
                <kbd className="ml-1 border border-current/30 px-1 font-mono">
                    D
                </kbd>
            </TooltipContent>
        </Tooltip>
    )
}
