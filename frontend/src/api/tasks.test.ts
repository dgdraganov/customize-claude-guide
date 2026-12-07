import { afterEach, describe, expect, it, vi } from 'vitest'

import { ApiError, createTask, deleteTask } from './tasks'

function mockFetch(status: number, body?: unknown) {
  const response = new Response(body === undefined ? null : JSON.stringify(body), { status })
  const fetchMock = vi.fn().mockResolvedValue(response)
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

describe('tasks API client', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('sends the title as JSON when creating a task', async () => {
    const fetchMock = mockFetch(201, { id: 1, title: 'Buy milk', done: false, createdAt: '' })

    const task = await createTask('Buy milk')

    expect(task.title).toBe('Buy milk')
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/tasks',
      expect.objectContaining({ method: 'POST', body: '{"title":"Buy milk"}' }),
    )
  })

  it('throws an ApiError with the server message on failure', async () => {
    mockFetch(400, { error: 'title must be between 1 and 200 characters' })

    const result = createTask('')

    await expect(result).rejects.toEqual(
      new ApiError(400, 'title must be between 1 and 200 characters'),
    )
  })

  it('resolves without a body on 204 No Content', async () => {
    mockFetch(204)

    await expect(deleteTask(1)).resolves.toBeUndefined()
  })
})
