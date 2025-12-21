<script setup>
import { computed } from 'vue'
import { useTaskStore } from '@/stores/taskStore'
import TaskItem from './TaskItem.vue'
import TaskDetail from './TaskDetail.vue'

const props = defineProps({
    tasks: {
        type: Array,
        default: () => []
    },
    loading: {
        type: Boolean,
        default: false
    }
})

const taskStore = useTaskStore()

// アコーディオンの展開状態（activeTaskIdと同期）
const expandedTask = computed({
    get: () => taskStore.activeTaskId ? [taskStore.activeTaskId] : [],
    set: (value) => {
        // v-expansion-panelsは配列で管理するため、最初の要素を取得
        const taskId = Array.isArray(value) && value.length > 0 ? value[0] : null
        taskStore.setActiveTask(taskId)
    }
})

// タスククリック
const handleTaskClick = (taskId) => {
    // 現在のactiveTaskIdと同じ場合は閉じる、違う場合は開く
    if (taskStore.activeTaskId === taskId) {
        taskStore.setActiveTask(null)
    } else {
        taskStore.setActiveTask(taskId)
    }
}

// ステータス切り替え
const handleToggle = async (task, newStatus) => {
    try {
        await taskStore.updateTask({
        id: task.id,
        title: task.title,
        description: task.description || '',
        priority: task.priority,
        status: newStatus,
        due_date: task.due_date || null
        })
    } catch (error) {
        console.error('Failed to toggle task status:', error)
    }
}
</script>

<template>
    <div class="task-list">
        <!-- ローディング -->
        <div v-if="loading" class="text-center py-8">
            <v-progress-circular indeterminate color="primary" />
        </div>

        <!-- タスク一覧 -->
        <v-expansion-panels
            v-else-if="tasks.length > 0"
            v-model="expandedTask"
            variant="accordion"
        >
            <v-expansion-panel
                v-for="task in tasks"
                :key="task.id"
                :value="task.id"
            >
                <!-- 折りたたみ時のヘッダー（TaskItem） -->
                <v-expansion-panel-title hide-actions>
                    <div @click.stop="handleTaskClick(task.id)" style="width: 100%;">
                        <TaskItem
                            :task="task"
                            :is-active="expandedTask.includes(task.id)"
                            @toggle="(newStatus) => handleToggle(task, newStatus)"
                        />
                    </div>
                </v-expansion-panel-title>

                <!-- 展開時の内容（TaskDetail） -->
                <v-expansion-panel-text>
                    <TaskDetail :task="task" />
                </v-expansion-panel-text>
            </v-expansion-panel>
        </v-expansion-panels>

        <!-- 空状態 -->
        <v-card v-else class="text-center pa-8">
            <v-icon size="64" color="grey">mdi-clipboard-text-outline</v-icon>
            <div class="text-h6 text-grey mt-4">タスクがありません</div>
            <div class="text-caption text-grey">新しいタスクを作成してください</div>
        </v-card>
    </div>
</template>

<style scoped>
.task-list {
    margin-top: 16px;
}

/* expansion-panel-titleの内部パディングを調整 */
:deep(.v-expansion-panel-title) {
    padding: 0 !important;
}
</style>