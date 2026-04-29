import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { todoApi } from '../api/todo'

export const useTodoStore = defineStore('todo', () => {
  const todos = ref([])
  const loading = ref(false)
  const error = ref(null)
  const activeFilter = ref('all')

  const filteredTodos = computed(() => {
    if (activeFilter.value === 'all') return todos.value
    return todos.value.filter((t) => t.status === activeFilter.value)
  })

  function clearError() {
    error.value = null
  }

  async function fetchTodos() {
    loading.value = true
    error.value = null
    try {
      const res = await todoApi.getAll()
      todos.value = res.data
    } catch (e) {
      error.value = e.response?.data?.error || '載入失敗'
    } finally {
      loading.value = false
    }
  }

  async function addTodo(title) {
    loading.value = true
    error.value = null
    try {
      const res = await todoApi.create(title)
      todos.value.unshift(res.data)
    } catch (e) {
      error.value = e.response?.data?.error || '新增失敗'
    } finally {
      loading.value = false
    }
  }

  async function toggleTodo(todo) {
    const newStatus = todo.status === 'done' ? 'active' : 'done'
    const original = todo.status
    todo.status = newStatus
    try {
      await todoApi.update(todo.id, { status: newStatus })
    } catch (e) {
      todo.status = original
      error.value = e.response?.data?.error || '更新失敗'
    }
  }

  async function updateTitle(todo, title) {
    const original = todo.title
    todo.title = title
    try {
      await todoApi.update(todo.id, { title })
    } catch (e) {
      todo.title = original
      error.value = e.response?.data?.error || '更新失敗'
    }
  }

  async function removeTodo(id) {
    const index = todos.value.findIndex((t) => t.id === id)
    const [removed] = todos.value.splice(index, 1)
    try {
      await todoApi.delete(id)
    } catch (e) {
      todos.value.splice(index, 0, removed)
      error.value = e.response?.data?.error || '刪除失敗'
    }
  }

  function setFilter(filter) {
    activeFilter.value = filter
  }

  return {
    todos,
    loading,
    error,
    activeFilter,
    filteredTodos,
    clearError,
    fetchTodos,
    addTodo,
    toggleTodo,
    updateTitle,
    removeTodo,
    setFilter,
  }
})
