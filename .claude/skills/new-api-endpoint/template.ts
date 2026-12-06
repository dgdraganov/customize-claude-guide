// Reference template used by the /new-api-endpoint skill.
// Claude reads this file only when the skill runs, so it costs no context otherwise.

import { z } from 'zod'
import type { Request, Response } from 'express'

const ParamsSchema = z.object({
  id: z.string().uuid(),
})

const BodySchema = z.object({
  // define the request body fields here
})

export async function handlerName(req: Request, res: Response) {
  const params = ParamsSchema.safeParse(req.params)
  const body = BodySchema.safeParse(req.body)

  if (!params.success || !body.success) {
    return res.status(400).json({ error: 'Invalid request' })
  }

  // implement the endpoint logic here

  return res.status(200).json({ data: null })
}
