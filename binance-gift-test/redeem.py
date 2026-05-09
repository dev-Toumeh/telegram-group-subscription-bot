import os, time, hmac, hashlib, urllib.parse, requests, json
from dotenv import load_dotenv
from datetime import datetime

load_dotenv()

API_KEY = os.getenv("BINANCE_API_KEY")
API_SECRET = os.getenv("BINANCE_API_SECRET")
GIFT_CODE = os.getenv("GIFT_CODE")

BASE = "https://api.binance.com"
PATH = "/sapi/v1/giftcard/redeemCode"

params = {
    "code": GIFT_CODE,
    "timestamp": int(time.time() * 1000),
    "recvWindow": 5000,
}

query = urllib.parse.urlencode(params)
signature = hmac.new(
    API_SECRET.encode(),
    query.encode(),
    hashlib.sha256
).hexdigest()

url = f"{BASE}{PATH}?{query}&signature={signature}"

headers = {
    "X-MBX-APIKEY": API_KEY
}

try:
    response = requests.post(url, headers=headers, timeout=15)

    log_entry = {
        "time": datetime.utcnow().isoformat(),
        "http_status": response.status_code,
        "request_url": url,
        "response": response.text
    }

except Exception as e:
    log_entry = {
        "time": datetime.utcnow().isoformat(),
        "error": str(e)
    }

with open("redeem.log", "a") as f:
    f.write(json.dumps(log_entry) + "\n")

print(json.dumps(log_entry, indent=2))
