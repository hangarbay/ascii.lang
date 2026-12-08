#!/usr/bin/env python3
"""Regenerate example sequence and architecture diagrams with exact alignment.

The validator treats diagram geometry as normative, so the example specs are
generated rather than hand-drawn. Run from the repository root:

    python3 scripts/fix-diagrams.py
"""

import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent


def render_sequence(participants, messages):
    widths = [len(name) + 4 for name in participants]
    gap = 7
    for _, _, message in messages:
        gap = max(gap, len(message[0]) + 6)
    starts, centers, cursor = [], [], 0
    for width in widths:
        starts.append(cursor)
        centers.append(cursor + width // 2)
        cursor += width + gap
    total = cursor - gap

    def blank():
        return [" "] * total

    def put(line, index, char):
        line[index] = char

    top = blank()
    for start, width in zip(starts, widths):
        put(top, start, "+")
        for i in range(start + 1, start + width - 1):
            put(top, i, "-")
        put(top, start + width - 1, "+")

    names = blank()
    for name, start, width in zip(participants, starts, widths):
        put(names, start, "|")
        put(names, start + width - 1, "|")
        text = " " + name.ljust(width - 4)[: width - 4] + " "
        for offset, char in enumerate(text):
            put(names, start + 1 + offset, char)

    bottom = blank()
    for start, width, center in zip(starts, widths, centers):
        put(bottom, start, "+")
        put(bottom, start + width - 1, "+")
        for i in range(start + 1, start + width - 1):
            put(bottom, i, "-")
        put(bottom, center, "+")

    def lifelines():
        line = blank()
        for center in centers:
            put(line, center, "|")
        return "".join(line).rstrip()

    index = dict(zip(participants, centers))

    def labelled(source, target, text):
        line = blank()
        for center in centers:
            put(line, center, "|")
        low, high = sorted((index[source], index[target]))
        for offset, char in enumerate(text):
            put(line, low + 2 + offset, char)
        return "".join(line).rstrip()

    def arrow(source, target, forward):
        line = blank()
        for center in centers:
            put(line, center, "|")
        low, high = sorted((index[source], index[target]))
        if forward:
            for i in range(low + 1, high - 1):
                put(line, i, "-")
            put(line, high - 1, ">")
        else:
            put(line, low + 1, "<")
            for i in range(low + 2, high):
                put(line, i, "-")
        return "".join(line).rstrip()

    def note(participant, text):
        line = blank()
        for center in centers:
            put(line, center, "|")
        start = index[participant] + 2
        for offset, char in enumerate(text):
            if start + offset >= total:
                break
            put(line, start + offset, char)
        return "".join(line).rstrip()

    rows = ["".join(top).rstrip(), "".join(names).rstrip(), "".join(bottom).rstrip(), lifelines()]
    for source, target, text in messages:
        if source == target:
            rows.append(note(source, text))
            continue
        rows.append(labelled(source, target, text[0]))
        rows.append(arrow(source, target, text[1] == "fwd"))
    rows.append(lifelines())
    return rows


def replace_block(path, header, body_lines):
    target = ROOT / path
    lines = target.read_text().splitlines()
    try:
        start = next(i for i, line in enumerate(lines) if line.strip() == header)
    except StopIteration:
        raise SystemExit(f"{path}: missing {header!r}")
    indent = lines[start][: len(lines[start]) - len(lines[start].lstrip())] + "  "
    end = start + 1
    while end < len(lines) and lines[end].strip() != "":
        end += 1
    lines[start + 1 : end] = [indent + line if line else "" for line in body_lines]
    target.write_text("\n".join(lines) + "\n")


PROJECT = "docs/examples/golang/task-board/ascii/project.ascii"
SERVICE = "docs/examples/golang/task-board/ascii/service.ascii"
STORE = "docs/examples/golang/task-board/ascii/store.ascii"
API = "docs/examples/golang/task-board/ascii/api.ascii"
TODO = "docs/examples/golang/todo-list/ascii/todo-list.ascii"


def main():
    replace_block(
        PROJECT,
        "sequence create-and-list",
        render_sequence(
            ["Client", "HTTP API", "Task Service", "Repository"],
            [
                ("Client", "HTTP API", ("POST /tasks", "fwd")),
                ("HTTP API", "Task Service", ("CreateTask(input)", "fwd")),
                ("Task Service", "Repository", ("Insert(task)", "fwd")),
                ("Task Service", "Repository", ("created task", "bwd")),
                ("HTTP API", "Task Service", ("task", "bwd")),
                ("Client", "HTTP API", ("201 + task JSON", "bwd")),
                ("Client", "HTTP API", ("GET /tasks", "fwd")),
                ("HTTP API", "Task Service", ("ListTasks(filter)", "fwd")),
                ("Task Service", "Repository", ("FindAll(filter)", "fwd")),
                ("Task Service", "Repository", ("matching tasks", "bwd")),
                ("HTTP API", "Task Service", ("ordered tasks", "bwd")),
                ("Client", "HTTP API", ("200 + list JSON", "bwd")),
            ],
        ),
    )
    replace_block(
        PROJECT,
        "sequence invalid-create",
        render_sequence(
            ["Client", "HTTP API", "Task Service"],
            [
                ("Client", "HTTP API", ("POST invalid", "fwd")),
                ("HTTP API", "Task Service", ("CreateTask(input)", "fwd")),
                ("HTTP API", "Task Service", ("raise InvalidTitle", "bwd")),
                ("Client", "HTTP API", ("400 + error JSON", "bwd")),
            ],
        ),
    )
    replace_block(
        PROJECT,
        "sequence complete-task",
        render_sequence(
            ["Client", "HTTP API", "Task Service", "Repository"],
            [
                ("Client", "HTTP API", ("PATCH /tasks/17", "fwd")),
                ("HTTP API", "Task Service", ("CompleteTask(17)", "fwd")),
                ("Task Service", "Repository", ("FindByID(17)", "fwd")),
                ("Task Service", "Repository", ("task", "bwd")),
                ("Task Service", "Repository", ("Save(completed)", "fwd")),
                ("Task Service", "Repository", ("saved task", "bwd")),
                ("HTTP API", "Task Service", ("completed task", "bwd")),
                ("Client", "HTTP API", ("200 + task JSON", "bwd")),
            ],
        ),
    )
    replace_block(
        SERVICE,
        "sequence create-validation-order",
        render_sequence(
            ["Client", "Task Service", "Repository"],
            [
                ("Client", "Task Service", ("CreateTask(input)", "fwd")),
                ("Task Service", "Task Service", ("validate title and priority")),
                ("Client", "Task Service", ("InvalidPriority", "bwd")),
                ("Task Service", "Repository", ("no insert", "fwd")),
            ],
        ),
    )

    for header, request, response in [
        ("sequence add-task-success", 'AddTask(title)', 'Task(1, title, false)'),
        ("sequence add-task-rejected", 'AddTask("  ")', "raise EmptyTitle"),
        ("sequence complete-task-success", "CompleteTask(1)", 'Task(1, title, true)'),
        ("sequence complete-task-not-found", "CompleteTask(404)", "raise TaskNotFound"),
    ]:
        replace_block(
            TODO,
            header,
            render_sequence(
                ["Caller", "TodoList"],
                [("Caller", "TodoList", (request, "fwd")), ("Caller", "TodoList", (response, "bwd"))],
            ),
        )

    replace_block(
        TODO,
        "architecture todo-list",
        [
            "+--------------------+       +-----------------------+",
            "|       Caller       |------>|       TodoList        |",
            "| add / complete /   |       | validate and manage   |",
            "| remove / list      |       | task state            |",
            "+--------------------+       +-----------+-----------+",
            "                                          |",
            "                                          v",
            "                                +---------------------+",
            "                                |  Task collection    |",
            "                                |  ordered tasks and  |",
            "                                |  next task ID       |",
            "                                +---------------------+",
        ],
    )
    replace_block(
        STORE,
        "architecture repository-boundary",
        [
            "+--------------+      +----------------------+",
            "| Task Service |----->|   Task Repository    |",
            "+--------------+      |  ordered task state  |",
            "                      |  monotonic next ID   |",
            "                      +----------------------+",
        ],
    )

    api = ROOT / API
    text = api.read_text()
    marker = "    if a validly formed task ID has no matching task -> return 404 JSON error"
    if marker in text and "unknown route" not in text:
        text = text.replace(marker, marker + "\n    else -> return 404 JSON error for an unknown route", 1)
        api.write_text(text)
    print("diagrams regenerated")


if __name__ == "__main__":
    sys.exit(main())
