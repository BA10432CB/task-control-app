<script setup>
import { ref } from 'vue'
import { useTaskStore } from '@/stores/taskStore'
import SubtaskItem from './SubtaskItem.vue'

const props = defineProps({
    taskId: {
        type: String,
        required: true
    },
    subtasks: {
        type: Array,
        default: () => []
}
})

const taskStore = useTaskStore()

// 新規サブタスク入力
const newSubtaskTitle = ref('')
const isAdding = ref(false)

// サブタスク追加
const addSubtask = async () => {
    if (!newSubtaskTitle.value.trim()) return

    isAdding.value = true
    try {
        await taskStore.createSubtask(props.taskId, {
            title: newSubtaskTitle.value,
            description: ''
        })
        newSubtaskTitle.value = ''
    } catch (error) {
        console.error('Failed to add subtask:', error)
    } finally {
        isAdding.value = false
    }
}

// サブタスク更新
const updateSubtask = async (updatedSubtask) => {
    try {
        await taskStore.updateSubtask(updatedSubtask.id, {
            title: updatedSubtask.title,
            description: updatedSubtask.description || '',
            status: updatedSubtask.status
        })
    } catch (error) {
        console.error('Failed to update subtask:', error)
    }
}

// サブタスク削除
const deleteSubtask = async (subtaskId) => {
if (!confirm('このサブタスクを削除しますか？')) return

try {
    await taskStore.deleteSubtask(subtaskId)
} catch (error) {
    console.error('Failed to delete subtask:', error)
}
}
</script>

<template>
    <div class="subtask-list">
        <!-- サブタスク一覧 -->
        <v-list v-if="subtasks && subtasks.length > 0" density="compact">
            <SubtaskItem
                v-for="subtask in subtasks"
                :key="subtask.id"
                :subtask="subtask"
                @update="updateSubtask"
                @delete="deleteSubtask"
            />
        </v-list>

        <!-- 空状態 -->
        <div v-else class="text-center text-grey py-4">
            サブタスクがありません
        </div>

        <!-- 新規サブタスク追加フォーム -->
        <v-card-actions>
            <v-text-field
                v-model="newSubtaskTitle"
                placeholder="サブタスクを追加..."
                density="compact"
                variant="outlined"
                hide-details
                :disabled="isAdding"
                @keyup.enter="$event.target.blur()"
            />
            <v-btn
                icon="mdi-plus"
                color="primary"
                :loading="isAdding"
                :disabled="!newSubtaskTitle.trim()"
                @click="addSubtask"
            />
        </v-card-actions>
    </div>
</template>

<style scoped>
.subtask-list {
    margin-top: 8px;
}
</style>