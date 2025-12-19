<script setup>
import { computed } from 'vue'
import { STATUS, PRIORITY_COLORS, PRIORITY_LABELS } from '@/utils/constant'

const props = defineProps({
    task: {
        type: Object,
        required: true
    },
    isActive: {
        type: Boolean,
        default: false
    }
})

const emit = defineEmits(['click', 'toggle'])

// 完了状態
const isCompleted = computed(() => props.task.status === STATUS.COMPLETED)

// サブタスク進捗
const subtaskProgress = computed(() => {
    if (!props.task.subtasks || props.task.subtasks.length === 0) {
        return null
    }
    const completed = props.task.subtasks.filter(s => s.status === STATUS.COMPLETED).length
    const total = props.task.subtasks.length
    return { completed, total }
})

// ステータス切り替え
const toggleStatus = () => {
    const newStatus = isCompleted.value ? STATUS.PENDING : STATUS.COMPLETED
    emit('toggle', newStatus)
}

// タスククリック
const handleClick = () => {
    emit('click')
}
</script>

<template>
    <v-list-item
        :class="{ 'text-decoration-line-through': isCompleted }"
        @click="handleClick"
    >
        <!-- チェックボックス -->
        <template v-slot:prepend>
            <v-checkbox
                :model-value="isCompleted"
                @click.stop
                @update:model-value="toggleStatus"
                hide-details
                density="compact"
            />
        </template>

        <!-- タスクタイトル -->
        <v-list-item-title>
        {{ task.title }}
        </v-list-item-title>

        <!-- 優先度チップ -->
        <template v-slot:append>
            <v-chip
                :color="PRIORITY_COLORS[task.priority]"
                size="small"
                class="mr-2"
            >
                {{ PRIORITY_LABELS[task.priority] }}
            </v-chip>

            <!-- サブタスク進捗 -->
            <v-chip
                v-if="subtaskProgress"
                size="small"
                variant="outlined"
                class="mr-2"
            >
                {{ subtaskProgress.completed }}/{{ subtaskProgress.total }}
            </v-chip>

            <!-- 展開アイコン -->
            <v-icon>
                {{ isActive ? 'mdi-chevron-up' : 'mdi-chevron-down' }}
            </v-icon>
        </template>
    </v-list-item>
</template>

<style scoped>
.text-decoration-line-through {
    opacity: 0.6;
}

.v-list-item {
    cursor: pointer;
}
</style>