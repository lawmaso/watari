from apps.desktop.ui.api.client import get_api
from apps.desktop.ui.app import Watari

if __name__ == "__main__":
    app = Watari(api=get_api())
    app.mainloop()
