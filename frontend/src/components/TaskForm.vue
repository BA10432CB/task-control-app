<script setup>
import { ref } from 'vue'
import { useTaskStore } from '@/stores/taskStore'
import { PRIORITY, PRIORITY_LABELS } from '@/utils/constant'
import VueDatePicker from '@vuepic/vue-datepicker'
import '@vuepic/vue-datepicker/dist/main.css'

const props = defineProps({
    show: {
        type: Boolean,
        default: false
    }
})

const emit = defineEmits(['close'])

const taskStore = useTaskStore()

// フォームデータ
const formData = ref({
    title: '',
    description: '',
    priority: PRIORITY.MEDIUM,
    due_date: null
})

// 保存中フラグ
const isSaving = ref(false)

// 優先度選択肢
const priorityOptions = [
    { value: PRIORITY.LOW, title: PRIORITY_LABELS[PRIORITY.LOW] },
    { value: PRIORITY.MEDIUM, title: PRIORITY_LABELS[PRIORITY.MEDIUM] },
    { value: PRIORITY.HIGH, title: PRIORITY_LABELS[PRIORITY.HIGH] }
]

// タスク作成
const createTask = async () => {
    if (!formData.value.title.trim()) {
        alert('タイトルを入力してください')
        return
    }

    isSaving.value = true
    try {
        // 日付をRFC3339形式に変換
        let dueDate = null
        if (formData.value.due_date) {
            const date = new Date(formData.value.due_date)
            dueDate = date.toISOString()
        }
        await taskStore.createTask({
            title: formData.value.title,
            description: formData.value.description || '',
            priority: formData.value.priority,
            due_date: dueDate
        })

        // フォームをリセット
        resetForm()
        
        // フォームを閉じる
        emit('close')
    } catch (error) {
        console.error('Failed to create task:', error)
        alert('タスクの作成に失敗しました')
    } finally {
        isSaving.value = false
    }
}

// フォームリセット
const resetForm = () => {
    formData.value = {
        title: '',
        description: '',
        priority: PRIORITY.MEDIUM,
        due_date: ''
    }
}

// キャンセル
const cancel = () => {
    resetForm()
    emit('close')
}
</script>

<template>
    <v-card v-if="show" class="mb-4">
        <v-card-title class="bg-primary">
            <v-icon class="mr-2">mdi-plus-circle</v-icon>
                新規タスク作成
            </v-card-title>

            <v-card-text class="pt-4">
            <!-- タイトル -->
                <v-text-field
                    v-model="formData.title"
                    label="タイトル *"
                    variant="outlined"
                    density="comfortable"
                    :disabled="isSaving"
                    autofocus
                />

                <!-- 説明 -->
                <v-textarea
                    v-model="formData.description"
                    label="説明"
                    variant="outlined"
                    rows="3"
                    density="comfortable"
                    :disabled="isSaving"
                />

                <!-- 優先度と期限 -->
                <v-row dense>
                    <v-col cols="6">
                        <v-select
                            v-model="formData.priority"
                            :items="priorityOptions"
                            label="優先度"
                            variant="outlined"
                            density="comfortable"
                            :disabled="isSaving"
                        />
                    </v-col>
                    <v-col cols="6">
                        <v-menu
                            v-model="dateMenu"
                            :close-on-content-click="false"
                            transition="scale-transition"
                            offset-y
                            min-width="auto"
                        >
                            <template v-slot:activator="{ props }">
                                <v-text-field
                                    v-model="formData.due_date"
                                    label="期限"
                                    prepend-icon="mdi-calendar"
                                    readonly
                                    variant="outlined"
                                    density="comfortable"
                                    :disabled="isSaving"
                                    v-bind="props"
                                />
                            </template>
                            <v-date-picker
                                v-model="formData.due_date"
                                @update:model-value="dateMenu = false"
                                :min="new Date().toISOString().substr(0, 10)"
                            />
                        </v-menu>
                    </v-col>
                </v-row>
            </v-card-text>

        <!-- アクションボタン -->
        <v-card-actions>
            <v-spacer />
            <v-btn
                variant="text"
                @click="cancel"
                :disabled="isSaving"
            >
                キャンセル
            </v-btn>
            <v-btn
                color="primary"
                @click="createTask"
                :loading="isSaving"
            >
                作成
            </v-btn>
        </v-card-actions>
    </v-card>
</template>