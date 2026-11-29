from __future__ import annotations
from typing import TYPE_CHECKING
import tkinter as tk


if TYPE_CHECKING:  # prevents circular import
    from apps.desktop.ui.app import Watari


def get_root(widget: tk.Widget) -> Watari:
    return widget.winfo_toplevel()  # type: ignore[return-value]
