import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'

import { TaskForm } from './TaskForm'

describe('TaskForm', () => {
  it('disables the Add button while the title is blank', async () => {
    render(<TaskForm onAdd={vi.fn()} />)

    await userEvent.type(screen.getByLabelText('New task'), '   ')

    expect(screen.getByRole('button', { name: 'Add' })).toBeDisabled()
  })

  it('submits the trimmed title and clears the input', async () => {
    const onAdd = vi.fn().mockResolvedValue(true)
    render(<TaskForm onAdd={onAdd} />)
    const input = screen.getByLabelText('New task')

    await userEvent.type(input, '  Buy milk  {Enter}')

    expect(onAdd).toHaveBeenCalledWith('Buy milk')
    expect(input).toHaveValue('')
  })

  it('keeps the title when adding fails', async () => {
    const onAdd = vi.fn().mockResolvedValue(false)
    render(<TaskForm onAdd={onAdd} />)
    const input = screen.getByLabelText('New task')

    await userEvent.type(input, 'Buy milk{Enter}')

    expect(input).toHaveValue('Buy milk')
  })
})
