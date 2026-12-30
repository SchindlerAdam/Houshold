from datetime import date, timedelta
from zoneinfo import ZoneInfo
from fastapi import FastAPI

app = FastAPI()
TZ = ZoneInfo("Europe/Budapest")


@app.get("/api/get_schedule_from_code")
def get_schedule(gyhg_account_place_code: str = "622311"):
    today = date.today()
    return {
        "data": {
            "bio": [(today + timedelta(days=7)).isoformat()],
            "mixed": [],
            "leftover": [(today + timedelta(days=1)).isoformat()],
            "recycle": [(today + timedelta(days=3)).isoformat()],
        }
    }