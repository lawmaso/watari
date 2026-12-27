"use client"

import { useEffect, useRef, useState } from "react"

/** Pixels per second */
const SPEED = 60
/** How long to wait after the user scrolls before moving again, in ms */
const RESUME_DELAY = 1500

/**
 * A row that scrolls sideways in an endless loop while its content overflows.
 * It pauses on hover, on keyboard focus and after a manual scroll, and never
 * moves on its own for users who prefer reduced motion.
 */
export function AutoScroll({ children }: { children: React.ReactNode }) {
    const container = useRef<HTMLDivElement>(null)
    const content = useRef<HTMLDivElement>(null)
    const copy = useRef<HTMLDivElement>(null)
    const hovered = useRef(false)
    const [looping, setLooping] = useState(false)

    useEffect(() => {
        const el = container.current!
        const row = content.current!
        const reduced = window.matchMedia("(prefers-reduced-motion: reduce)")
        const update = () =>
            setLooping(!reduced.matches && row.offsetWidth > el.clientWidth)

        const observer = new ResizeObserver(update)
        observer.observe(el)
        observer.observe(row)
        reduced.addEventListener("change", update)
        return () => {
            observer.disconnect()
            reduced.removeEventListener("change", update)
        }
    }, [])

    // The copy is hidden from assistive tech, so keep its links out of the tab order
    useEffect(() => {
        copy.current?.querySelectorAll("a").forEach((a) => (a.tabIndex = -1))
    }, [children, looping])

    useEffect(() => {
        if (!looping) return
        const el = container.current!
        const row = content.current!
        // Tracked separately because browsers may round scrollLeft
        let position = el.scrollLeft
        let last = performance.now()
        let resumeAt = 0
        let frame = requestAnimationFrame(function tick(now) {
            const elapsed = Math.min(Math.max(now - last, 0), 100)
            last = now

            if (Math.abs(el.scrollLeft - position) > 1) {
                position = el.scrollLeft
                resumeAt = now + RESUME_DELAY
            }
            const paused =
                hovered.current ||
                now < resumeAt ||
                el.matches(":focus-visible, :has(:focus-visible)")
            const next = paused ? position : position + (SPEED * elapsed) / 1000
            const wrapped = next >= row.offsetWidth ? next - row.offsetWidth : next
            if (wrapped !== position) {
                position = wrapped
                el.scrollLeft = position
            }
            frame = requestAnimationFrame(tick)
        })
        return () => cancelAnimationFrame(frame)
    }, [looping])

    return (
        <div
            ref={container}
            tabIndex={0}
            onPointerEnter={() => (hovered.current = true)}
            onPointerLeave={() => (hovered.current = false)}
            className="no-scrollbar flex overflow-x-auto p-px outline-none focus-visible:ring-1 focus-visible:ring-ring"
        >
            {/* The trailing padding matches the gap, so the loop has no seam */}
            <div ref={content} className="flex shrink-0 gap-4 pr-4">
                {children}
            </div>
            {looping && (
                <div
                    ref={copy}
                    aria-hidden
                    className="flex shrink-0 gap-4 pr-4"
                >
                    {children}
                </div>
            )}
        </div>
    )
}
