<script setup>
import { ref, watch, onMounted } from 'vue'
import { useReminderStore } from '@/stores/reminderStore'
import VueDatePicker from '@vuepic/vue-datepicker'
import '@vuepic/vue-datepicker/dist/main.css'

const props = defineProps({
    taskId: {
        type: String,
        required: false,
        default: null
    },
    reminders: {
        type: Array,
        default: () => []
    },
    autoOpen: {
        type: Boolean,
        default: false
    },
    hideAddButton: {
        type: Boolean,
        default: false
    },
    resetKey: {
        type: Number,
        default: 0
    }
})

const reminderStore = useReminderStore()

const emit = defineEmits(['formClosed'])

// 新規リマインダー入力
const showForm = ref(false)

// autoOpenを監視してフォームを開く/閉じる
watch(() => props.autoOpen, (newVal) => {
    showForm.value = newVal
}, { immediate: true })

// マウント時にもチェック
onMounted(() => {
    if (props.autoOpen) {
        showForm.value = true
    }
})

// resetKeyが変更されたら編集状態をクリア
watch(() => props.resetKey, () => {
    editingReminderId.value = null
    editedReminder.value = null
})
const newReminder = ref({
    title: '',
    notify_at: null,
    description: ''
})
const isAdding = ref(false)

// 繰り返し設定
const showRecurrenceSettings = ref(false)
const recurrencePattern = ref('')
const recurrenceWeekDays = ref([])
const recurrenceDayOfMonth = ref(1)
const recurrenceInterval = ref(1)
const recurrenceEndDate = ref(null)

// 編集中のリマインダー
const editingReminderId = ref(null)
const editedReminder = ref(null)
const isUpdating = ref(false)

// フォームを閉じる
const closeForm = () => {
    showForm.value = false
    emit('formClosed')
}

// 繰り返し設定をJSONに変換
const buildRecurrenceJSON = () => {
    if (!showRecurrenceSettings.value || !recurrencePattern.value) {
        return null
    }

    const recurrence = { pattern: recurrencePattern.value }

    if (recurrencePattern.value === 'weekly') {
        recurrence.days = recurrenceWeekDays.value
    } else if (recurrencePattern.value === 'monthly') {
        recurrence.day_of_month = recurrenceDayOfMonth.value
    } else if (recurrencePattern.value === 'custom') {
        recurrence.interval = recurrenceInterval.value
    }

    if (recurrenceEndDate.value) {
        recurrence.end_date = new Date(recurrenceEndDate.value).toISOString()
    }

    return JSON.stringify(recurrence)
}

// リマインダー追加
const addReminder = async () => {
    if (!newReminder.value.title.trim() || !newReminder.value.notify_at) return

    isAdding.value = true
    try {
        await reminderStore.createReminder({
            title: newReminder.value.title,
            notify_at: new Date(newReminder.value.notify_at).toISOString(),
            description: newReminder.value.description || null,
            recurrence: buildRecurrenceJSON(),
            task_id: props.taskId
        })
        // リセット
        newReminder.value = {
            title: '',
            notify_at: null,
            description: ''
        }
        showRecurrenceSettings.value = false
        recurrencePattern.value = ''
        recurrenceWeekDays.value = []
        recurrenceDayOfMonth.value = 1
        recurrenceInterval.value = 1
        recurrenceEndDate.value = null
        closeForm()
    } catch (error) {
        console.error('Failed to add reminder:', error)
    } finally {
        isAdding.value = false
    }
}

// 編集開始
const startEdit = (reminder) => {
    editingReminderId.value = reminder.id
    editedReminder.value = {
        id: reminder.id,
        title: reminder.title,
        notify_at: new Date(reminder.notify_at),
        description: reminder.description || '',
        task_id: reminder.task_id
    }

    // 繰り返し設定の復元
    if (reminder.recurrence) {
        try {
            const rec = JSON.parse(reminder.recurrence)
            showRecurrenceSettings.value = true
            recurrencePattern.value = rec.pattern || ''
            recurrenceWeekDays.value = rec.days || []
            recurrenceDayOfMonth.value = rec.day_of_month || 1
            recurrenceInterval.value = rec.interval || 1
            recurrenceEndDate.value = rec.end_date ? new Date(rec.end_date) : null
        } catch (e) {
            showRecurrenceSettings.value = false
            recurrencePattern.value = ''
        }
    } else {
        showRecurrenceSettings.value = false
        recurrencePattern.value = ''
        recurrenceWeekDays.value = []
        recurrenceDayOfMonth.value = 1
        recurrenceInterval.value = 1
        recurrenceEndDate.value = null
    }
}

// 編集キャンセル
const cancelEdit = () => {
    editingReminderId.value = null
    editedReminder.value = null
}

// リマインダー更新
const updateReminder = async () => {
    if (!editedReminder.value.title.trim() || !editedReminder.value.notify_at) return

    isUpdating.value = true
    try {
        await reminderStore.updateReminder({
            id: editedReminder.value.id,
            title: editedReminder.value.title,
            notify_at: new Date(editedReminder.value.notify_at).toISOString(),
            description: editedReminder.value.description || null,
            recurrence: buildRecurrenceJSON(),
            task_id: editedReminder.value.task_id
        })
        cancelEdit()
    } catch (error) {
        console.error('Failed to update reminder:', error)
    } finally {
        isUpdating.value = false
    }
}

// リマインダー削除
const deleteReminder = async (reminderId) => {
    if (!confirm('このリマインダーを削除しますか？')) return

    try {
        await reminderStore.deleteReminder(reminderId)
    } catch (error) {
        console.error('Failed to delete reminder:', error)
    }
}

// 日時フォーマット
const formatDateTime = (dateStr) => {
    if (!dateStr) return ''
    const date = new Date(dateStr)
    return date.toLocaleString('ja-JP', {
        month: 'numeric',
        day: 'numeric',
        hour: '2-digit',
        minute: '2-digit'
    })
}
</script>

<template>
    <div class="reminder-list">
        <!-- リマインダー一覧 -->
        <v-list v-if="reminders && reminders.length > 0" density="compact">
            <div v-for="reminder in reminders" :key="reminder.id">
                <!-- 編集モード -->
                <v-card v-if="editingReminderId === reminder.id" class="mb-2" variant="outlined">
                    <v-card-text>
                        <v-text-field
                            v-model="editedReminder.title"
                            label="タイトル *"
                            density="compact"
                            variant="outlined"
                            hide-details
                            class="mb-2"
                            :disabled="isUpdating"
                        />

                        <div class="mb-2">
                            <label class="text-caption text-medium-emphasis mb-1 d-block">通知日時 *</label>
                            <VueDatePicker
                                v-model="editedReminder.notify_at"
                                :enable-time-picker="true"
                                placeholder="通知日時を選択"
                                format="yyyy/MM/dd HH:mm"
                                :dark="true"
                                auto-apply
                                teleport="body"
                                :disabled="isUpdating"
                            />
                        </div>

                        <v-textarea
                            v-model="editedReminder.description"
                            label="説明"
                            density="compact"
                            variant="outlined"
                            rows="2"
                            hide-details
                            class="mb-2"
                            :disabled="isUpdating"
                        />

                        <!-- 繰り返し設定 -->
                        <v-checkbox
                            v-model="showRecurrenceSettings"
                            label="繰り返し設定"
                            density="compact"
                            hide-details
                            class="mb-2"
                            :disabled="isUpdating"
                        />

                        <div v-if="showRecurrenceSettings" class="ml-4 mb-2">
                            <v-select
                                v-model="recurrencePattern"
                                :items="[
                                    { title: '毎日', value: 'daily' },
                                    { title: '毎週', value: 'weekly' },
                                    { title: '毎月', value: 'monthly' },
                                    { title: 'カスタム', value: 'custom' }
                                ]"
                                label="繰り返しパターン"
                                density="compact"
                                variant="outlined"
                                hide-details
                                class="mb-2"
                                :disabled="isUpdating"
                            />

                            <v-select
                                v-if="recurrencePattern === 'weekly'"
                                v-model="recurrenceWeekDays"
                                :items="[
                                    { title: '月', value: 0 },
                                    { title: '火', value: 1 },
                                    { title: '水', value: 2 },
                                    { title: '木', value: 3 },
                                    { title: '金', value: 4 },
                                    { title: '土', value: 5 },
                                    { title: '日', value: 6 }
                                ]"
                                label="曜日を選択"
                                multiple
                                chips
                                density="compact"
                                variant="outlined"
                                hide-details
                                class="mb-2"
                                :disabled="isUpdating"
                            />

                            <v-text-field
                                v-if="recurrencePattern === 'monthly'"
                                v-model.number="recurrenceDayOfMonth"
                                label="日付（1-31）"
                                type="number"
                                min="1"
                                max="31"
                                density="compact"
                                variant="outlined"
                                hide-details
                                class="mb-2"
                                :disabled="isUpdating"
                            />

                            <v-text-field
                                v-if="recurrencePattern === 'custom'"
                                v-model.number="recurrenceInterval"
                                label="間隔（日数）"
                                type="number"
                                min="1"
                                density="compact"
                                variant="outlined"
                                hide-details
                                class="mb-2"
                                :disabled="isUpdating"
                            />
                        </div>
                    </v-card-text>

                    <v-card-actions>
                        <v-spacer />
                        <v-btn
                            size="small"
                            variant="text"
                            @click="cancelEdit"
                            :disabled="isUpdating"
                        >
                            キャンセル
                        </v-btn>
                        <v-btn
                            size="small"
                            color="primary"
                            @click="updateReminder"
                            :loading="isUpdating"
                            :disabled="!editedReminder.title || !editedReminder.notify_at"
                        >
                            保存
                        </v-btn>
                    </v-card-actions>
                </v-card>

                <!-- 通常表示 -->
                <v-list-item
                    v-else
                    class="reminder-item"
                    @click="startEdit(reminder)"
                    style="cursor: pointer;"
                >
                    <template v-slot:prepend>
                        <v-icon size="small" color="orange">mdi-bell-outline</v-icon>
                    </template>

                    <v-list-item-title>
                        {{ reminder.title }}
                    </v-list-item-title>

                    <v-list-item-subtitle>
                        {{ formatDateTime(reminder.notify_at) }}
                    </v-list-item-subtitle>

                    <!-- 削除ボタン -->
                    <template v-slot:append>
                        <v-btn
                            icon="mdi-delete"
                            variant="text"
                            size="small"
                            color="error"
                            @click.stop="deleteReminder(reminder.id)"
                        />
                    </template>
                </v-list-item>
            </div>
        </v-list>

        <!-- 空状態 -->
        <div v-else class="text-center text-grey py-2">
            リマインダーがありません
        </div>

        <!-- 追加ボタン -->
        <v-btn
            v-if="!showForm && !hideAddButton"
            size="small"
            variant="text"
            prepend-icon="mdi-plus"
            @click="showForm = true"
            class="mt-2"
        >
            リマインダーを追加
        </v-btn>

        <!-- 新規リマインダー追加フォーム -->
        <v-card v-if="showForm" class="mt-2" variant="outlined">
            <v-card-text>
                <v-text-field
                    v-model="newReminder.title"
                    label="タイトル *"
                    density="compact"
                    variant="outlined"
                    hide-details
                    class="mb-2"
                    :disabled="isAdding"
                />

                <div class="mb-2">
                    <label class="text-caption text-medium-emphasis mb-1 d-block">通知日時 *</label>
                    <VueDatePicker
                        v-model="newReminder.notify_at"
                        :enable-time-picker="true"
                        placeholder="通知日時を選択"
                        format="yyyy/MM/dd HH:mm"
                        :dark="true"
                        auto-apply
                        teleport="body"
                        :disabled="isAdding"
                    />
                </div>

                <v-textarea
                    v-model="newReminder.description"
                    label="説明"
                    density="compact"
                    variant="outlined"
                    rows="2"
                    hide-details
                    class="mb-2"
                    :disabled="isAdding"
                />

                <!-- 繰り返し設定 -->
                <v-checkbox
                    v-model="showRecurrenceSettings"
                    label="繰り返し設定"
                    density="compact"
                    hide-details
                    class="mb-2"
                    :disabled="isAdding"
                />

                <div v-if="showRecurrenceSettings" class="ml-4 mb-2">
                    <v-select
                        v-model="recurrencePattern"
                        :items="[
                            { title: '毎日', value: 'daily' },
                            { title: '毎週', value: 'weekly' },
                            { title: '毎月', value: 'monthly' },
                            { title: 'カスタム', value: 'custom' }
                        ]"
                        label="繰り返しパターン"
                        density="compact"
                        variant="outlined"
                        hide-details
                        class="mb-2"
                        :disabled="isAdding"
                    />

                    <v-select
                        v-if="recurrencePattern === 'weekly'"
                        v-model="recurrenceWeekDays"
                        :items="[
                            { title: '月', value: 0 },
                            { title: '火', value: 1 },
                            { title: '水', value: 2 },
                            { title: '木', value: 3 },
                            { title: '金', value: 4 },
                            { title: '土', value: 5 },
                            { title: '日', value: 6 }
                        ]"
                        label="曜日を選択"
                        multiple
                        chips
                        density="compact"
                        variant="outlined"
                        hide-details
                        class="mb-2"
                        :disabled="isAdding"
                    />

                    <v-text-field
                        v-if="recurrencePattern === 'monthly'"
                        v-model.number="recurrenceDayOfMonth"
                        label="日付（1-31）"
                        type="number"
                        min="1"
                        max="31"
                        density="compact"
                        variant="outlined"
                        hide-details
                        class="mb-2"
                        :disabled="isAdding"
                    />

                    <v-text-field
                        v-if="recurrencePattern === 'custom'"
                        v-model.number="recurrenceInterval"
                        label="間隔（日数）"
                        type="number"
                        min="1"
                        density="compact"
                        variant="outlined"
                        hide-details
                        class="mb-2"
                        :disabled="isAdding"
                    />
                </div>
            </v-card-text>

            <v-card-actions>
                <v-spacer />
                <v-btn
                    size="small"
                    variant="text"
                    @click="closeForm"
                    :disabled="isAdding"
                >
                    キャンセル
                </v-btn>
                <v-btn
                    size="small"
                    color="primary"
                    @click="addReminder"
                    :loading="isAdding"
                    :disabled="!newReminder.title || !newReminder.notify_at"
                >
                    追加
                </v-btn>
            </v-card-actions>
        </v-card>
    </div>
</template>

<style scoped>
.reminder-list {
    margin-top: 8px;
}

.reminder-item {
    border-left: 3px solid rgb(var(--v-theme-orange));
    margin-bottom: 4px;
}
</style>
