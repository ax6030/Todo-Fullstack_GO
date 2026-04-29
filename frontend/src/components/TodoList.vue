<template>
  <div class="todo-list-wrapper">
    <div class="filter-tabs">
      <button
        v-for="f in filters"
        :key="f.value"
        class="filter-tab"
        :class="{ active: store.activeFilter === f.value }"
        @click="store.setFilter(f.value)"
      >
        {{ f.label }}
      </button>
    </div>

    <ul v-if="store.filteredTodos.length" class="list">
      <TodoItem
        v-for="todo in store.filteredTodos"
        :key="todo.id"
        :todo="todo"
        @toggle="store.toggleTodo"
        @update="store.updateTitle"
        @remove="store.removeTodo"
      />
    </ul>

    <p v-else class="empty-state">
      {{ store.activeFilter === 'all' ? '尚無 Todo，新增一個吧！' : '此篩選條件下沒有項目' }}
    </p>
  </div>
</template>

<script setup>
import { useTodoStore } from '../stores/todo'
import TodoItem from './TodoItem.vue'

const store = useTodoStore()

const filters = [
  { label: '全部', value: 'all' },
  { label: '進行中', value: 'active' },
  { label: '已完成', value: 'done' },
]
</script>

<style scoped>
.todo-list-wrapper {
  border: 1px solid #e5e7eb;
  border-radius: 12px;
  overflow: hidden;
}
.filter-tabs {
  display: flex;
  border-bottom: 1px solid #e5e7eb;
  background: #f9fafb;
}
.filter-tab {
  flex: 1;
  padding: 10px;
  border: none;
  background: none;
  font-size: 14px;
  cursor: pointer;
  color: #6b7280;
  transition: all 0.15s;
}
.filter-tab.active {
  color: #6366f1;
  font-weight: 600;
  border-bottom: 2px solid #6366f1;
  background: #fff;
}
.list {
  list-style: none;
  margin: 0;
  padding: 0;
}
.empty-state {
  text-align: center;
  color: #9ca3af;
  padding: 40px 16px;
  font-size: 14px;
}
</style>
