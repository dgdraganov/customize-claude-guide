/** A task as returned by the Go API (see backend/internal/task/task.go). */
export interface Task {
  id: number
  title: string
  done: boolean
  createdAt: string
}

/** Fields that can be changed with PATCH /api/tasks/{id}. */
export type TaskPatch = Partial<Pick<Task, 'title' | 'done'>>
