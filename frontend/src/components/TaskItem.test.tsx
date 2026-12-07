import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'

import type { Task } from '../types'
import { TaskItem } from './TaskItem'

const task: Task = { id: 7, title: 'Buy milk', done: false, createdAt: '2026-01-01T00:00:00Z' }

describe('TaskItem', () => {
  it('calls onToggle with the task when the checkbox is clicked', async () => {
    const onToggle = vi.fn()
    render(<TaskItem task={task} onToggle={onToggle} onDelete={vi.fn()} />)

    await userEvent.click(screen.getByRole('checkbox'))

    expect(onToggle).toHaveBeenCalledWith(task)
  })

  it('calls onDelete with the task id when the delete button is clicked', async () => {
    const onDelete = vi.fn()
    render(<TaskItem task={task} onToggle={vi.fn()} onDelete={onDelete} />)

    await userEvent.click(screen.getByRole('button', { name: 'Delete "Buy milk"' }))

    expect(onDelete).toHaveBeenCalledWith(7)
  })
})
