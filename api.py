"""Flask API for a small SQLite-backed user store."""

from __future__ import annotations

import sqlite3
import threading
from pathlib import Path
from typing import Any

from flask import Flask, current_app, g, jsonify, request


app = Flask(__name__)
app.config["DATABASE"] = str(Path(__file__).with_name("test.db"))

active: list[str] = []
_active_lock = threading.Lock()
MAX_ACTIVE_USERS = 3


def get_db() -> sqlite3.Connection:
    """Get the current request's database connection, creating it if needed."""
    if "db" not in g:
        g.db = sqlite3.connect(current_app.config["DATABASE"])
        g.db.row_factory = sqlite3.Row
    return g.db


@app.teardown_appcontext
def close_db(_error: BaseException | None) -> None:
    """Close the database connection at the end of the application context."""
    connection = g.pop("db", None)
    if connection is not None:
        connection.close()


def init_db() -> None:
    """Create the user table if it does not already exist."""
    database_path = app.config["DATABASE"]
    with sqlite3.connect(database_path) as connection:
        connection.execute(
            "CREATE TABLE IF NOT EXISTS users "
            "(id INTEGER PRIMARY KEY, name TEXT NOT NULL)"
        )


@app.post("/adduser")
def add_user():
    """Create a user from a JSON object containing a nonempty name."""
    payload: Any = request.get_json(silent=True)
    if not isinstance(payload, dict):
        return jsonify({"error": "Request body must be a JSON object"}), 400

    name = payload.get("name")
    if not isinstance(name, str) or not name.strip():
        return jsonify({"error": "name must be a nonempty string"}), 400

    cursor = get_db().execute("INSERT INTO users (name) VALUES (?)", (name.strip(),))
    get_db().commit()
    return jsonify({"id": cursor.lastrowid, "name": name.strip()}), 201


@app.get("/user/<int:uid>")
def get_user(uid: int):
    """Return one user, or a 404 response if the ID does not exist."""
    row = get_db().execute(
        "SELECT id, name FROM users WHERE id = ?", (uid,)
    ).fetchone()
    if row is None:
        return jsonify({"error": "notfound"}), 404
    return jsonify({"id": row["id"], "name": row["name"]}), 200


@app.get("/activate/<uid>")
def activate(uid: str):
    """Mark a user as active and keep only the most recent three IDs."""
    with _active_lock:
        active.append(uid)
        del active[:-MAX_ACTIVE_USERS]
        current_active = list(active)
    return jsonify({"status": "active", "active": current_active}), 200


@app.get("/slow")
def slow():
    """Return the same arithmetic result as the original loops in constant time."""
    # sum(i*j) for i in [1, 999999], j in [0, 99]
    result = (999_999 * 1_000_000 // 2) * (99 * 100 // 2)
    return jsonify({"result": result}), 200


@app.get("/wrong")
def wrong():
    """Return a valid JSON response without raising a deliberate exception."""
    return jsonify({"msg": "ok", "data": 10}), 200


init_db()


if __name__ == "__main__":
    app.run(host="127.0.0.1", port=8080, debug=False)
