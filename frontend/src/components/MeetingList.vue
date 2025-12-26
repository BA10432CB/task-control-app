<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { useMeetingStore } from '@/stores/meetingStore'
import VueDatePicker from '@vuepic/vue-datepicker'
import '@vuepic/vue-datepicker/dist/main.css'

const props = defineProps({
    taskId: {
        type: String,
        required: false,
        default: null
    },
    meetings: {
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

const meetingStore = useMeetingStore()

const emit = defineEmits(['formClosed'])

// 新規会議入力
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
    editingMeetingId.value = null
    editedMeeting.value = null
})
const newMeeting = ref({
    title: '',
    start_time: null,
    end_time: null,
    location: ''
})
const isAdding = ref(false)

// 繰り返し設定
const showRecurrenceSettings = ref(false)
const recurrencePattern = ref('')
const recurrenceWeekDays = ref([])
const recurrenceDayOfMonth = ref(1)
const recurrenceInterval = ref(1)
const recurrenceEndDate = ref(null)

// 編集中の会議
const editingMeetingId = ref(null)
const editedMeeting = ref(null)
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

// 会議追加
const addMeeting = async () => {
    if (!newMeeting.value.title.trim() || !newMeeting.value.start_time) return

    isAdding.value = true
    try {
        await meetingStore.createMeeting({
            title: newMeeting.value.title,
            start_time: new Date(newMeeting.value.start_time).toISOString(),
            end_time: newMeeting.value.end_time ? new Date(newMeeting.value.end_time).toISOString() : null,
            location: newMeeting.value.location || null,
            recurrence: buildRecurrenceJSON(),
            task_id: props.taskId
        })
        // リセット
        newMeeting.value = {
            title: '',
            start_time: null,
            end_time: null,
            location: ''
        }
        showRecurrenceSettings.value = false
        recurrencePattern.value = ''
        recurrenceWeekDays.value = []
        recurrenceDayOfMonth.value = 1
        recurrenceInterval.value = 1
        recurrenceEndDate.value = null
        closeForm()
    } catch (error) {
        console.error('Failed to add meeting:', error)
    } finally {
        isAdding.value = false
    }
}

// 編集開始
const startEdit = (meeting) => {
    editingMeetingId.value = meeting.id
    editedMeeting.value = {
        id: meeting.id,
        title: meeting.title,
        start_time: new Date(meeting.start_time),
        end_time: meeting.end_time ? new Date(meeting.end_time) : null,
        location: meeting.location || '',
        task_id: meeting.task_id
    }

    // 繰り返し設定の復元
    if (meeting.recurrence) {
        try {
            const rec = JSON.parse(meeting.recurrence)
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
    editingMeetingId.value = null
    editedMeeting.value = null
}

// 会議更新
const updateMeeting = async () => {
    if (!editedMeeting.value.title.trim() || !editedMeeting.value.start_time) return

    isUpdating.value = true
    try {
        await meetingStore.updateMeeting({
            id: editedMeeting.value.id,
            title: editedMeeting.value.title,
            start_time: new Date(editedMeeting.value.start_time).toISOString(),
            end_time: editedMeeting.value.end_time ? new Date(editedMeeting.value.end_time).toISOString() : null,
            location: editedMeeting.value.location || null,
            recurrence: buildRecurrenceJSON(),
            task_id: editedMeeting.value.task_id
        })
        cancelEdit()
    } catch (error) {
        console.error('Failed to update meeting:', error)
    } finally {
        isUpdating.value = false
    }
}

// 会議削除
const deleteMeeting = async (meetingId) => {
    if (!confirm('この会議を削除しますか？')) return

    try {
        await meetingStore.deleteMeeting(meetingId)
    } catch (error) {
        console.error('Failed to delete meeting:', error)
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
    <div class="meeting-list">
        <!-- 会議一覧 -->
        <v-list v-if="meetings && meetings.length > 0" density="compact">
            <div v-for="meeting in meetings" :key="meeting.id">
                <!-- 編集モード -->
                <v-card v-if="editingMeetingId === meeting.id" class="mb-2" variant="outlined">
                    <v-card-text>
                        <v-text-field
                            v-model="editedMeeting.title"
                            label="タイトル *"
                            density="compact"
                            variant="outlined"
                            hide-details
                            class="mb-2"
                            :disabled="isUpdating"
                        />

                        <div class="mb-2">
                            <label class="text-caption text-medium-emphasis mb-1 d-block">開始日時 *</label>
                            <VueDatePicker
                                v-model="editedMeeting.start_time"
                                :enable-time-picker="true"
                                placeholder="開始日時を選択"
                                format="yyyy/MM/dd HH:mm"
                                :dark="true"
                                auto-apply
                                teleport="body"
                                :disabled="isUpdating"
                            />
                        </div>

                        <div class="mb-2">
                            <label class="text-caption text-medium-emphasis mb-1 d-block">終了日時</label>
                            <VueDatePicker
                                v-model="editedMeeting.end_time"
                                :enable-time-picker="true"
                                placeholder="終了日時を選択"
                                format="yyyy/MM/dd HH:mm"
                                :dark="true"
                                auto-apply
                                teleport="body"
                                :disabled="isUpdating"
                            />
                        </div>

                        <v-text-field
                            v-model="editedMeeting.location"
                            label="場所 / URL"
                            density="compact"
                            variant="outlined"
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
                            @click="updateMeeting"
                            :loading="isUpdating"
                            :disabled="!editedMeeting.title || !editedMeeting.start_time"
                        >
                            保存
                        </v-btn>
                    </v-card-actions>
                </v-card>

                <!-- 通常表示 -->
                <v-list-item
                    v-else
                    class="meeting-item"
                    @click="startEdit(meeting)"
                    style="cursor: pointer;"
                >
                    <template v-slot:prepend>
                        <v-icon size="small" color="blue">mdi-calendar-clock</v-icon>
                    </template>

                    <v-list-item-title>
                        {{ meeting.title }}
                    </v-list-item-title>

                    <v-list-item-subtitle>
                        {{ formatDateTime(meeting.start_time) }}
                        <span v-if="meeting.location"> • {{ meeting.location }}</span>
                    </v-list-item-subtitle>

                    <!-- 削除ボタン -->
                    <template v-slot:append>
                        <v-btn
                            icon="mdi-delete"
                            variant="text"
                            size="small"
                            color="error"
                            @click.stop="deleteMeeting(meeting.id)"
                        />
                    </template>
                </v-list-item>
            </div>
        </v-list>

        <!-- 空状態 -->
        <div v-else class="text-center text-grey py-2">
            会議がありません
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
            会議を追加
        </v-btn>

        <!-- 新規会議追加フォーム -->
        <v-card v-if="showForm" class="mt-2" variant="outlined">
            <v-card-text>
                <v-text-field
                    v-model="newMeeting.title"
                    label="タイトル *"
                    density="compact"
                    variant="outlined"
                    hide-details
                    class="mb-2"
                    :disabled="isAdding"
                />

                <div class="mb-2">
                    <label class="text-caption text-medium-emphasis mb-1 d-block">開始日時 *</label>
                    <VueDatePicker
                        v-model="newMeeting.start_time"
                        :enable-time-picker="true"
                        placeholder="開始日時を選択"
                        format="yyyy/MM/dd HH:mm"
                        :dark="true"
                        auto-apply
                        teleport="body"
                        :disabled="isAdding"
                    />
                </div>

                <div class="mb-2">
                    <label class="text-caption text-medium-emphasis mb-1 d-block">終了日時</label>
                    <VueDatePicker
                        v-model="newMeeting.end_time"
                        :enable-time-picker="true"
                        placeholder="終了日時を選択"
                        format="yyyy/MM/dd HH:mm"
                        :dark="true"
                        auto-apply
                        teleport="body"
                        :disabled="isAdding"
                    />
                </div>

                <v-text-field
                    v-model="newMeeting.location"
                    label="場所 / URL"
                    density="compact"
                    variant="outlined"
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
                    @click="addMeeting"
                    :loading="isAdding"
                    :disabled="!newMeeting.title || !newMeeting.start_time"
                >
                    追加
                </v-btn>
            </v-card-actions>
        </v-card>
    </div>
</template>

<style scoped>
.meeting-list {
    margin-top: 8px;
}

.meeting-item {
    border-left: 3px solid rgb(var(--v-theme-blue));
    margin-bottom: 4px;
}
</style>
