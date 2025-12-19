<script setup>
import { computed } from 'vue'
import { STATUS, STATUS_COLORS } from '@/utils/constant'

const props = defineProps({
    subtask: {
        type: Object,
        required: true
    }
})

const emit = defineEmits(['update', 'delete'])

// ステータスに応じたチェック
const isCompleted = computed(() => props.subtask.status === STATUS.COMPLETED)

// ステータス変更ハンドラ
const toggleStatus = () => {
    const newStatus = isCompleted.value ? STATUS.PENDING : STATUS.COMPLETED
    emit('update', { ...props.subtask, status: newStatus })
}

// 削除ハンドラ
const deleteSubtask = () => {
    emit('delete', props.subtask.id)
}
</script>

<template>
    <v-list-item
        :class="{ 'text-decoration-line-through': isCompleted }"
    >
        <template v-slot:prepend>
        <v-checkbox
            :value="isCompleted"
            @update:model-value="toggleStatus"
            hide-details
            density="compact"
        ></v-checkbox>
        </template>

        <!-- サブタスクタイトル -->
        <v-list-item-title>
            {{ subtask.title }}
        </v-list-item-title>

        <!-- 期限表示 -->
        <v-list-item-subtitle v-if="subtask.due_date">
            期限: {{ new Date(subtask.due_date).toLocaleDateString('ja-JP') }}
        </v-list-item-subtitle>

        <!-- 削除ボタン -->>
        <template v-slot:append>
            <v-btn
                icon="mdi-delete"
                variant="text"
                size="small"
                color="error"
                @click="handleDelete"
            />
        </template>
    </v-list-item>
</template>


<style scoped>
.text-decoration-line-through {
    opacity: 0.6;
}
</style>