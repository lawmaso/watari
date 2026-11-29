import { createUrl, PLAY } from "@/lib/app";

export default defineContentScript({
    matches: [createUrl(PLAY)],
    async main() {
        const board = document.getElementById("playing_board");
        if (!board) {
            console.error("[watari] No board found to scroll to")
            return;
        }

        board.scrollIntoView({
            behavior: "smooth"
        });
    }
});
