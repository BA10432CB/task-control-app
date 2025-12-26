<script setup>
import { ref, computed, onMounted } from 'vue'
import { useTaskStore } from '@/stores/taskStore'
import { useMeetingStore } from '@/stores/meetingStore'
import { useReminderStore } from '@/stores/reminderStore'
import { STATUS, PRIORITY, STATUS_LABELS, PRIORITY_LABELS, PRIORITY_COLORS } from '@/utils/constant'
import SubtaskList from './SubtaskList.vue'
import MeetingList from './MeetingList.vue'
import ReminderList from './ReminderList.vue'
import VueDatePicker from '@vuepic/vue-datepicker'
import '@vuepic/vue-datepicker/dist/main.css'

const props = defineProps({
    task: {
        type: Object,
        required: true
    }
})

const taskStore = useTaskStore()
const meetingStore = useMeetingStore()
const reminderStore = useReminderStore()

// 編集可能なフィールド
const editedTask = ref({ ...props.task })

// タスクに紐づく会議とリマインダー
const taskMeetings = computed(() => meetingStore.getMeetingsByTaskId(props.task.id))
const taskReminders = computed(() => reminderStore.getRemindersByTaskId(props.task.id))

// マウント時に会議とリマインダーを取得
onMounted(async () => {
    await Promise.all([
        meetingStore.fetchMeetings(props.task.id),
        reminderStore.fetchReminders(props.task.id)
    ])
})

// 保存中フラグ
const isSaving = ref(false)

// ステータス選択肢
const statusOptions = [
    { value: STATUS.PENDING, title: STATUS_LABELS[STATUS.PENDING] },
    { value: STATUS.IN_PROGRESS, title: STATUS_LABELS[STATUS.IN_PROGRESS] },
    { value: STATUS.COMPLETED, title: STATUS_LABELS[STATUS.COMPLETED] }
]

// 優先度選択肢
const priorityOptions = [
    { value: PRIORITY.LOW, title: PRIORITY_LABELS[PRIORITY.LOW] },
    { value: PRIORITY.MEDIUM, title: PRIORITY_LABELS[PRIORITY.MEDIUM] },
    { value: PRIORITY.HIGH, title: PRIORITY_LABELS[PRIORITY.HIGH] }
]

// 保存
const saveTask = async () => {
    isSaving.value = true
    try {
        await taskStore.updateTask({
        id: editedTask.value.id,
        title: editedTask.value.title,
        description: editedTask.value.description || '',
        priority: editedTask.value.priority,
        status: editedTask.value.status,
        due_date: editedTask.value.due_date || null
        })
    } catch (error) {
        console.error('Failed to save task:', error)
    } finally {
        isSaving.value = false
    }
}

// 削除
const deleteTask = async () => {
    if (!confirm('このタスクを削除しますか？')) return

    try {
        await taskStore.deleteTask(props.task.id)
    } catch (error) {
        console.error('Failed to delete task:', error)
    }
}
</script>

<template>
    <v-card-text>
        <!-- タイトル編集 -->
        <v-text-field
            v-model="editedTask.title"
            label="タイトル"
            variant="outlined"
            density="compact"
            @blur="saveTask"
        />

        <!-- 説明編集 -->
        <v-textarea
            v-model="editedTask.description"
            label="説明"
            variant="outlined"
            rows="3"
            density="compact"
            @blur="saveTask"
        />

        <!-- ステータスと優先度 -->
        <v-row dense>
        <v-col cols="6">
            <v-select
            v-model="editedTask.status"
            :items="statusOptions"
            label="ステータス"
            variant="outlined"
            density="compact"
            @update:model-value="saveTask"
            />
        </v-col>
        <v-col cols="6">
            <v-select
            v-model="editedTask.priority"
            :items="priorityOptions"
            label="優先度"
            variant="outlined"
            density="compact"
            @update:model-value="saveTask"
            />
        </v-col>
        </v-row>

        <!-- 期限 -->
        <div class="mb-4">
            <label class="text-caption text-medium-emphasis mb-1 d-block">期限</label>
            <VueDatePicker
                v-model="editedTask.due_date"
                :enable-time-picker="false"
                :min-date="new Date()"
                placeholder="期限を選択"
                format="yyyy/MM/dd"
                :dark="true"
                auto-apply
                teleport="body"
                @update:model-value="saveTask"
            />
        </div>

        <!-- サブタスク一覧 -->
        <v-divider class="my-4" />
        <div class="text-subtitle-2 mb-2">サブタスク</div>
        <SubtaskList
            :task-id="task.id"
            :subtasks="task.subtasks"
        />

        <!-- 会議一覧 -->
        <v-divider class="my-4" />
        <div class="text-subtitle-2 mb-2">会議</div>
        <MeetingList
            :task-id="task.id"
            :meetings="taskMeetings"
        />

        <!-- リマインダー一覧 -->
        <v-divider class="my-4" />
        <div class="text-subtitle-2 mb-2">リマインダー</div>
        <ReminderList
            :task-id="task.id"
            :reminders="taskReminders"
        />

        <!-- アクションボタン -->
        <v-card-actions class="mt-4">
        <v-spacer />
        <v-btn
            color="error"
            variant="text"
            @click="deleteTask"
        >
            削除
        </v-btn>
        </v-card-actions>
    </v-card-text>
</template>