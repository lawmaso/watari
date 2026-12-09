"use client"

import { CheckIcon, UsersIcon, XIcon } from "lucide-react"
import { useState } from "react"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
    Command,
    CommandEmpty,
    CommandGroup,
    CommandInput,
    CommandItem,
    CommandList,
} from "@/components/ui/command"
import {
    Popover,
    PopoverContent,
    PopoverTrigger,
} from "@/components/ui/popover"
import { useAnalyticsParams } from "@/hooks/use-analytics-params"
import { seriesColor } from "@/lib/analytics/history"
import { MAX_HISTORY_USERS, PARAM } from "@/lib/analytics/params"

export interface PickableUser {
    uid: number
    username: string
    rank: number | null
}

/** Chooses which users the history compares; the selection lives in `?uids=`. */
export function UserPicker({
    users,
    selected,
    names,
}: {
    users: PickableUser[]
    selected: number[]
    names: Record<number, string>
}) {
    const { setParams } = useAnalyticsParams()
    const [open, setOpen] = useState(false)
    const set = (uids: number[]) =>
        setParams({ [PARAM.uids]: uids.join(",") || null })
    const toggle = (uid: number) =>
        set(
            selected.includes(uid)
                ? selected.filter((u) => u !== uid)
                : [...selected, uid]
        )
    const full = selected.length >= MAX_HISTORY_USERS

    return (
        <div className="flex flex-wrap items-center gap-2">
            <Popover open={open} onOpenChange={setOpen}>
                <PopoverTrigger render={<Button variant="outline" size="sm" />}>
                    <UsersIcon />
                    Users
                    <span className="text-muted-foreground tabular-nums">
                        {selected.length}/{MAX_HISTORY_USERS}
                    </span>
                </PopoverTrigger>
                <PopoverContent align="start" className="w-64 p-0">
                    <Command>
                        <CommandInput placeholder="Find a user…" />
                        <CommandList>
                            <CommandEmpty>No user found.</CommandEmpty>
                            <CommandGroup heading="On the leaderboard now">
                                {users.map((u) => {
                                    const on = selected.includes(u.uid)
                                    return (
                                        <CommandItem
                                            key={u.uid}
                                            value={`${u.username} ${u.uid}`}
                                            disabled={!on && full}
                                            onSelect={() => toggle(u.uid)}
                                        >
                                            <span className="w-8 font-mono text-muted-foreground tabular-nums">
                                                {u.rank === null
                                                    ? "—"
                                                    : `#${u.rank}`}
                                            </span>
                                            <span className="flex-1 truncate">
                                                {u.username}
                                            </span>
                                            {on && <CheckIcon />}
                                        </CommandItem>
                                    )
                                })}
                            </CommandGroup>
                        </CommandList>
                    </Command>
                </PopoverContent>
            </Popover>
            {selected.map((uid, i) => (
                <Badge key={uid} variant="outline" className="gap-1.5 pr-0.5">
                    <span
                        className="size-2 rounded-full"
                        style={{ background: seriesColor(i) }}
                    />
                    {names[uid] ?? uid}
                    <Button
                        variant="ghost"
                        size="icon-xs"
                        className="size-4"
                        aria-label={`Remove ${names[uid] ?? uid}`}
                        onClick={() => toggle(uid)}
                    >
                        <XIcon />
                    </Button>
                </Badge>
            ))}
        </div>
    )
}
