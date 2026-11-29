from abc import ABC, abstractmethod
from apps.desktop.core.models import Leaderboard, User

class WatariAPI(ABC):
    @abstractmethod
    def get_leaderboard(self, leaderboard: Leaderboard) -> list[User]:
        pass
    
    @abstractmethod
    def refresh(self, leaderboard: Leaderboard) -> float:
        pass

def get_api() -> WatariAPI:
    # NOTE: defer import to prevent circular import error
    from apps.desktop.ui.api.local import LocalWatariAPI
    return LocalWatariAPI()
