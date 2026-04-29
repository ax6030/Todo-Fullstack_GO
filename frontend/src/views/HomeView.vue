<template>
  <main class="home">
    <h1 class="page-title">Todo App</h1>
    <TodoForm :loading="store.loading" @submit="store.addTodo" />
    <LoadingSpinner v-if="store.loading" />
    <TodoList v-else />
    <ErrorToast :message="store.error" @close="store.clearError" />
  </main>
</template>

<script setup>
import { onMounted } from 'vue'
import { useTodoStore } from '../stores/todo'
import TodoForm from '../components/TodoForm.vue'
import TodoList from '../components/TodoList.vue'
import LoadingSpinner from '../components/LoadingSpinner.vue'
import ErrorToast from '../components/ErrorToast.vue'

const store = useTodoStore()

onMounted(() => {
  store.fetchTodos()
})
</script>

<style scoped>
.home {
  max-width: 600px;
  margin: 0 auto;
  padding: 40px 16px;
}
.page-title {
  font-size: 28px;
  font-weight: 700;
  color: #111827;
  margin-bottom: 24px;
  text-align: center;
}
</style>
