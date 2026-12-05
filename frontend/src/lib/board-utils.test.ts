import { describe, expect, it } from "vitest"
import {
  assigneeIds,
  dateColumn,
  dependencyLinks,
  isItemDone,
  itemStatus,
  parseDependencyValue,
} from "./board-utils"
import type { Column } from "./types"

const status: Column = {
  id: "status",
  title: "Status",
  type: "status",
  width: 120,
  labels: [
    { id: "todo", name: "To do", color: "#ccc" },
    { id: "done", name: "Done", color: "#0f0" },
  ],
}
const people: Column = { id: "people", title: "Owner", type: "people", width: 140 }
const due: Column = { id: "due", title: "Due date", type: "date", width: 120 }
const start: Column = { id: "start", title: "Start date", type: "date", width: 120 }
const dependency: Column = { id: "dep", title: "Dependencies", type: "dependency", width: 140 }

describe("board-utils", () => {
  it("finds the due date column before other date columns", () => {
    expect(dateColumn([start, due])?.id).toBe("due")
  })

  it("reads status labels and completion", () => {
    expect(itemStatus([status], { status: "todo" })?.name).toBe("To do")
    expect(isItemDone([status], { status: "todo" })).toBe(false)
    expect(isItemDone([status], { status: "done" })).toBe(true)
  })

  it("normalizes dependency values in both storage formats", () => {
    expect(parseDependencyValue(["a", "a", "b"])).toEqual({ itemIds: ["a", "b"], mode: "all" })
    expect(parseDependencyValue({ ids: ["x"], mode: "ANY" })).toEqual({ itemIds: ["x"], mode: "any" })
    expect(dependencyLinks([dependency], { dep: { itemIds: ["a"], mode: "all" } })).toEqual([
      { columnId: "dep", itemIds: ["a"], mode: "all" },
    ])
  })

  it("supports legacy string and array people values", () => {
    expect(assigneeIds([people], { people: "u1" })).toEqual(["u1"])
    expect(assigneeIds([people], { people: ["u1", "u2"] })).toEqual(["u1", "u2"])
    expect(assigneeIds([people], {})).toEqual([])
  })
})
