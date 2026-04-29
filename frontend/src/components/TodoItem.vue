<template>
  <li class="todo-item" :class="{ done: todo.status === 'done' }">
    <input
      class="checkbox"
      type="checkbox"
      :checked="todo.status === 'done'"
      @change="$emit('toggle', todo)"
    />
    <span v-if="!editing" class="title" @dblclick="startEdit">{{ todo.title }}</span>
    <input
      v-else
      ref="editInput"
      v-model="editTitle"
      class="edit-input"
      @blur="confirmEdit"
      @keyup.enter="confirmEdit"
      @keyup.escape="cancelEdit"
    />
    <button class="delete-btn" title="刪除" @click="$emit('remove', todo.id)">&#x2715;</button>
  </li>
</template>

<script setup>
import { ref, nextTick } from 'vue'

const props = defineProps({ todo: Object })
const emit = defineEmits(['toggle', 'update', 'remove'])

const editing = ref(false)
const editTitle = ref('')
const editInput = ref(null)

async function startEdit() {
  editTitle.value = props.todo.title
  editing.value = true
  await nextTick()
  editInput.value?.focus()
}

function confirmEdit() {
  const trimmed = editTitle.value.trim()
  if (trimmed && trimmed !== props.todo.title) {
    emit('update', props.todo, trimmed)
  }
  editing.value = false
}

function cancelEdit() {
  editing.value = false
}
</script>

<style scoped>
.todo-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 16px;
  border-bottom: 1px solid #f3f4f6;
  transition: background 0.15s;
}
.todo-item:hover {
  background: #f9fafb;
}
.todo-item.done .title {
  text-decoration: line-through;
  color: #9ca3af;
}
.checkbox {
  width: 18px;
  height: 18px;
  accent-color: #6366f1;
  cursor: pointer;
  flex-shrink: 0;
}
.title {
  flex: 1;
  font-size: 15px;
  cursor: text;
  word-break: break-word;
}
.edit-input {
  flex: 1;
  padding: 4px 8px;
  border: 1px solid #6366f1;
  border-radius: 4px;
  font-size: 15px;
  outline: none;
}
.delete-btn {
  background: none;
  border: none;
  color: #d1d5db;
  cursor: pointer;
  font-size: 16px;
  line-height: 1;
  padding: 4px;
  border-radius: 4px;
  transition: color 0.15s;
  flex-shrink: 0;
}
.delete-btn:hover {
  color: #ef4444;
}
</style>
