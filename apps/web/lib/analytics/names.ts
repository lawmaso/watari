import "server-only"

import { getUserProfile } from "./queries"
import type { LeaderboardRow } from "./types"

/** Usernames for uids, from the snapshot where possible and profiles otherwise. */
export async function resolveNames(
    uids: number[],
    rows: LeaderboardRow[] = []
) {
    const names: Record<number, string> = Object.fromEntries(
        rows.map((r) => [r.uid, r.username])
    )
    const missing = uids.filter((u) => !(u in names))
    const profiles = await Promise.all(missing.map((u) => getUserProfile(u)))
    for (const p of profiles) if (p) names[p.uid] = p.username
    return names
}
