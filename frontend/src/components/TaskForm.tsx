import { useState, type FormEvent } from 'react'

interface TaskFormProps {
  /** Adds a task. Resolves to true on success, so the input can be cleared. */
  onAdd: (title: string) => Promise<boolean>
}

export function TaskForm({ onAdd }: TaskFormProps) {
  const [title, setTitle] = useState('')
  const trimmed = title.trim()

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!trimmed) return
    if (await onAdd(trimmed)) setTitle('')
  }

  return (
    <form className="task-form" onSubmit={handleSubmit}>
      <input
        aria-label="New task"
        placeholder="What needs doing?"
        maxLength={200}
        value={title}
        onChange={(event) => setTitle(event.target.value)}
      />
      <button type="submit" disabled={!trimmed}>
        Add
      </button>
    </form>
  )
}
