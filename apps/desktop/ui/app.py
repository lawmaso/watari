import tkinter as tk
import tkinter.ttk as ttk

import apps.desktop.ui.config as config
from apps.desktop.core.models import Leaderboard
from apps.desktop.ui.api.client import WatariAPI
from apps.desktop.ui.base.frames import WatariFrame
from apps.desktop.ui.tabs.leaderboard import WatariLeaderboardTab
from apps.desktop.ui.theme.main import Theme, DEFAULT_THEME


class Watari(tk.Tk):
    api:         WatariAPI
    theme:       Theme
    notebook:    ttk.Notebook
    monthly_tab: WatariFrame
    global_tab:  WatariFrame

    def __init__(self, api: WatariAPI, theme: Theme = DEFAULT_THEME):
        super().__init__()

        self.api = api
        self.theme = theme

        self._setup()  # can't use _configure due to tk internals
        self._build()

    def _setup(self):
        self.title(config.APP_TITLE)
        self.geometry(f"{config.INIT_WIDTH}x{config.INIT_HEIGHT}")
        self.resizable(width=True, height=True)
        self.configure(bg=self.theme.palette.bg)

    def _build(self):
        self.theme.apply_ttk_styles(ttk.Style(self))

        self.notebook = ttk.Notebook(self, style="watari.TNotebook")
        self.notebook.pack(
            fill=tk.BOTH,
            expand=True,
            pady=self.theme.spacing.top_py
        )

        self.add_tab(WatariLeaderboardTab(
            self.notebook,
            on_load=lambda: self.api.get_leaderboard(Leaderboard.MONTHLY)
        ), title=Leaderboard.MONTHLY.value.capitalize())

        self.add_tab(WatariLeaderboardTab(
            self.notebook,
            on_load=lambda: self.api.get_leaderboard(Leaderboard.GLOBAL)
        ), title=Leaderboard.GLOBAL.value.capitalize())

    def add_tab(self, tab: WatariLeaderboardTab, title: str):
        self.notebook.add(tab, text=title)
