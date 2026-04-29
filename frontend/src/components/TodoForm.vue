<template>
  <form class="todo-form" @submit.prevent="submit">
    <input
      v-model="title"
      class="form-input"
      type="text"
      placeholder="新增 Todo..."
      maxlength="255"
      :disabled="loading"
    />
    <button class="submit-btn" type="submit" :disabled="!title.trim() || loading">
      新增
    </button>
  </form>
</template>

<script setup>
import { ref } from 'vue'

const props = defineProps({ loading: Boolean })
const emit = defineEmits(['submit'])

const title = ref('')

function submit() {
  const trimmed = title.value.trim()
  if (!trimmed) return
  emit('submit', trimmed)
  title.value = ''
}
</script>

<style scoped>
.todo-form {
  display: flex;
  gap: 8px;
  margin-bottom: 24px;
}
.form-input {
  flex: 1;
  padding: 10px 14px;
  border: 1px solid #d1d5db;
  border-radius: 8px;
  font-size: 15px;
  outline: none;
  transition: border-color 0.2s;
}
.form-input:focus {
  border-color: #6366f1;
}
.form-input:disabled {
  background: #f9fafb;
}
.submit-btn {
  padding: 10px 20px;
  background: #6366f1;
  color: #fff;
  border: none;
  border-radius: 8px;
  font-size: 15px;
  cursor: pointer;
  transition: background 0.2s;
}
.submit-btn:hover:not(:disabled) {
  background: #4f46e5;
}
.submit-btn:disabled {
  background: #a5b4fc;
  cursor: not-allowed;
}
</style>
