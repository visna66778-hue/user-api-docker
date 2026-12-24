"""Small helpers for user storage, password storage, and activity tracking."""

from __future__ import annotations

import hashlib
import json
import os
import sqlite3
import threading
from collections.abc import Iterable, Mapping
from contextlib import closing


DATABASE_PATH = "users.db"
PASSWORDS_PATH = "passwords.txt"
PASSWORD_ITERATIONS = 310_000
MAX_ACTIVE_USERS = 5

# Kept public for callers that inspect the current activity list.
active_users: list[int | str] = []
_active_users_lock = threading.Lock()


def add_user(name: str, tags: Iterable[str] | None = None) -> int:
    """Insert a user and return the new database row ID.

    The ``users`` table must already exist with ``id``, ``name`` and ``tags``
    columns. Tags are stored as JSON.
    """
    user_tags = list(tags) if tags is not None else []
    user_tags.append("new")
    with closing(sqlite3.connect(DATABASE_PATH)) as connection:
        with connection:
            cursor = connection.execute(
                "INSERT INTO users (name, tags) VALUES (?, ?)",
                (name, json.dumps(user_tags)),
            )
            return int(cursor.lastrowid)


def store_password(user_id: int | str, password: str) -> None:
    """Append a salted PBKDF2 password record to the password store.

    Record format: ``user_id:pbkdf2_sha256$iterations$salt$digest``.
    """
    if not isinstance(password, str):
        raise TypeError("password must be a string")
    user_key = str(user_id)
    if ":" in user_key or "\n" in user_key or "\r" in user_key:
        raise ValueError("user_id cannot contain colons or line breaks")

    salt = os.urandom(16)
    digest = hashlib.pbkdf2_hmac(
        "sha256", password.encode("utf-8"), salt, PASSWORD_ITERATIONS
    )
    encoded_hash = (
        f"pbkdf2_sha256${PASSWORD_ITERATIONS}${salt.hex()}${digest.hex()}"
    )
    with open(PASSWORDS_PATH, "a", encoding="utf-8") as password_file:
        password_file.write(f"{user_key}:{encoded_hash}\n")


def set_active(user_id: int | str) -> None:
    """Add a user to the bounded list of active users safely across threads."""
    with _active_users_lock:
        active_users.append(user_id)
        del active_users[:-MAX_ACTIVE_USERS]


def get_user_by_name(name: str) -> dict[str, object] | None:
    """Return a user record by name, or ``None`` when no user matches.

    The returned ``tags`` value is decoded from its JSON representation.
    """
    with closing(sqlite3.connect(DATABASE_PATH)) as connection:
        row = connection.execute(
            "SELECT id, name, tags FROM users WHERE name = ?", (name,)
        ).fetchone()

    if row is None:
        return None

    user_id, user_name, tags_json = row
    try:
        tags = json.loads(tags_json) if tags_json else []
    except (TypeError, json.JSONDecodeError) as error:
        raise ValueError(f"Invalid tags JSON for user {user_id}") from error
    if not isinstance(tags, list):
        raise ValueError(f"Tags for user {user_id} must be a JSON list")

    return {"id": user_id, "name": user_name, "tags": tags}


def is_admin(user: Mapping[str, object] | None) -> bool:
    """Return whether a user record explicitly has the admin role."""
    return isinstance(user, Mapping) and user.get("role") == "admin"
