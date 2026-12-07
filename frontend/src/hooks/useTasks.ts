import { useEffect, useState } from 'react'

import { createTask, deleteTask, listTasks, updateTask } from '../api/tasks'
import type { Task } from '../types'

function errorMessage(err: unknown): string {
  return err instanceof Error ? err.message : 'Something went wrong'
}

/** Loads the task list and exposes actions that keep it in sync with the API. */
export function useTasks() {
  const [tasks, setTasks] = useState<Task[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    let cancelled = false
    listTasks()
      .then((data) => {
        if (!cancelled) setTasks(data)
      })
      .catch((err: unknown) => {
        if (!cancelled) setError(errorMessage(err))
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => {
      cancelled = true
    }
  }, [])

  /** Runs an action, records its error, and reports whether it succeeded. */
  async function run(action: () => Promise<void>): Promise<boolean> {
    setError(null)
    try {
      await action()
      return true
    } catch (err) {
      setError(errorMessage(err))
      return false
    }
  }

  function addTask(title: string) {
    return run(async () => {
      const task = await createTask(title)
      setTasks((prev) => [...prev, task])
    })
  }

  function toggleTask(task: Task) {
    return run(async () => {
      const updated = await updateTask(task.id, { done: !task.done })
      setTasks((prev) => prev.map((t) => (t.id === updated.id ? updated : t)))
    })
  }

  function removeTask(id: number) {
    return run(async () => {
      await deleteTask(id)
      setTasks((prev) => prev.filter((t) => t.id !== id))
    })
  }

  return { tasks, loading, error, addTask, toggleTask, removeTask }
}
