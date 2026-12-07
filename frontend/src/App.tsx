import { TaskForm } from './components/TaskForm'
import { TaskList } from './components/TaskList'
import { useTasks } from './hooks/useTasks'

export function App() {
  const { tasks, loading, error, addTask, toggleTask, removeTask } = useTasks()
  const remaining = tasks.filter((task) => !task.done).length

  return (
    <main className="app">
      <header>
        <h1>Acme Tasks</h1>
        {!loading && <p className="summary">{remaining} left to do</p>}
      </header>

      <TaskForm onAdd={addTask} />

      {error && (
        <p className="error" role="alert">
          {error}
        </p>
      )}

      {loading ? (
        <p className="empty">Loading…</p>
      ) : (
        <TaskList tasks={tasks} onToggle={toggleTask} onDelete={removeTask} />
      )}
    </main>
  )
}
