<script setup>
import { ref, computed } from 'vue'
import { STATUS } from '@/utils/constant'

const props = defineProps({
    subtask: {
        type: Object,
        required: true
    }
})

const emit = defineEmits(['update', 'delete'])

// 編集中フラグ
const isEditing = ref(false)
const editedTitle = ref(props.subtask.title)

// ステータスに応じたチェック
const isCompleted = computed(() => props.subtask.status === STATUS.COMPLETED)

// ステータス変更ハンドラ
const toggleStatus = () => {
    const newStatus = isCompleted.value ? STATUS.PENDING : STATUS.COMPLETED
    emit('update', { ...props.subtask, status: newStatus })
}

// 編集開始
const startEdit = () => {
    isEditing.value = true
    editedTitle.value = props.subtask.title
}

// 編集保存
const saveEdit = () => {
    if (editedTitle.value.trim() && editedTitle.value !== props.subtask.title) {
        emit('update', { ...props.subtask, title: editedTitle.value.trim() })
    }
    isEditing.value = false
}

// 編集キャンセル
const cancelEdit = () => {
    editedTitle.value = props.subtask.title
    isEditing.value = false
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
            :model-value="isCompleted"
            @update:model-value="toggleStatus"
            hide-details
            density="compact"
        ></v-checkbox>
        </template>

        <!-- サブタスクタイトル -->
        <v-list-item-title>
            <v-text-field
                v-if="isEditing"
                v-model="editedTitle"
                density="compact"
                variant="outlined"
                hide-details
                autofocus
                @blur="saveEdit"
                @keyup.enter="$event.target.blur()"
                @keyup.esc="cancelEdit"
            />
            <span
                v-else
                @click="startEdit"
                style="cursor: pointer;"
            >
                {{ subtask.title }}
            </span>
        </v-list-item-title>

        <!-- 期限表示 -->
        <v-list-item-subtitle v-if="subtask.due_date">
            期限: {{ new Date(subtask.due_date).toLocaleDateString('ja-JP') }}
        </v-list-item-subtitle>

        <!-- 削除ボタン -->
        <template v-slot:append>
            <v-btn
                icon="mdi-delete"
                variant="text"
                size="small"
                color="error"
                @click="deleteSubtask"
            />
        </template>
    </v-list-item>
</template>


<style scoped>
.text-decoration-line-through {
    opacity: 0.6;
}
</style>