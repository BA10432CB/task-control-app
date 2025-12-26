<script setup>
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { differenceInCalendarDays, startOfToday, startOfDay, parseISO } from 'date-fns'
import { useTaskStore } from '@/stores/taskStore'
import { useMeetingStore } from '@/stores/meetingStore'
import { useReminderStore } from '@/stores/reminderStore'
import { exportService } from '@/services/exportService'
import TaskForm from '@/components/TaskForm.vue'
import TaskList from '@/components/TaskList.vue'
import MeetingList from '@/components/MeetingList.vue'
import ReminderList from '@/components/ReminderList.vue'

const taskStore = useTaskStore()
const meetingStore = useMeetingStore()
const reminderStore = useReminderStore()

// タブ
const tab = ref('tasks')

// フォーム表示フラグ
const showCreateForm = ref(false)
const showMeetingForm = ref(false)
const showReminderForm = ref(false)

// インポートダイアログ
const showImportDialog = ref(false)
const importMode = ref('merge')
const selectedFile = ref(null)

// タブ変更カウンター（編集状態をリセットするために使用）
const tabChangeCounter = ref(0)

// スナックバー（通知）
const snackbar = ref({
	show: false,
	message: '',
	color: 'success'
})

// アクティブタスク
const activeTasks = computed(() => taskStore.activeTasks)

// 完了済みタスク
const completedTasks = computed(() => taskStore.completedTasks)

// ローディング状態
const loading = computed(() => taskStore.loading)

// 全てのミーティング
const allMeetings = computed(() => meetingStore.meetings)

// 全てのリマインダー
const allReminders = computed(() => reminderStore.reminders)

// 定期更新用のインターバルID
let refreshInterval = null

// ミーティングを時間帯別に分類
const meetingNotifications = computed(() => {
	const now = new Date()
	const thirtyMinutesLater = new Date(now.getTime() + 30 * 60 * 1000)

	return meetingStore.meetings
		.filter(meeting => !meeting.attended) // 参加済みは除外
		.map(meeting => {
			const startTime = new Date(meeting.start_time)
			const tenMinutesAfterStart = new Date(startTime.getTime() + 10 * 60 * 1000)

			// 30分前～開始時刻
			if (startTime >= now && startTime <= thirtyMinutesLater) {
				return {
					...meeting,
					type: 'upcoming',
					message: '30分以内のmtgがあります',
					startTime
				}
			}
			// 開始時刻～10分後
			else if (now >= startTime && now < tenMinutesAfterStart) {
				return {
					...meeting,
					type: 'started',
					message: '時間の過ぎたmtgがあります',
					startTime
				}
			}
			// 10分後以降
			else if (now >= tenMinutesAfterStart) {
				return {
					...meeting,
					type: 'missed',
					message: `${startTime.toLocaleTimeString('ja-JP', { hour: '2-digit', minute: '2-digit' })}からのmtgに参加しましたか？`,
					startTime
				}
			}
			return null
		})
		.filter(Boolean) // nullを除外
})

// 時間になったリマインダーを取得
const dueReminders = computed(() => {
	const now = new Date()

	return reminderStore.reminders.filter(reminder => {
		const notifyAt = new Date(reminder.notify_at)
		return notifyAt <= now
	})
})

// タスク期限切れ通知バナー
const taskDeadlineNotifications = computed(() => {
	const today = startOfToday()

	return taskStore.activeTasks
		.filter(task => task.due_date)
		.map(task => {
			const dueDate = startOfDay(parseISO(task.due_date))
			const daysUntilDue = differenceInCalendarDays(dueDate, today)

			if (daysUntilDue >= -365 && daysUntilDue <= 3) {
				let type, color, icon, message

				if (daysUntilDue < 0) {
					type = 'overdue'
					color = 'red-lighten-4'
					icon = 'mdi-alert-circle'
					message = `期限切れ（${Math.abs(daysUntilDue)}日経過）`
				} else if (daysUntilDue === 0) {
					type = 'today'
					color = 'orange-lighten-4'
					icon = 'mdi-clock-alert'
					message = '今日が期限です'
				} else if (daysUntilDue <= 3) {
					type = 'upcoming'
					color = 'blue-lighten-4'
					icon = 'mdi-information'
					message = `期限まであと${daysUntilDue}日`
				} else {
					return null
				}

				return { ...task, type, color, icon, message, daysUntilDue }
			}
			return null
		})
		.filter(Boolean)
		.sort((a, b) => a.daysUntilDue - b.daysUntilDue)
})

onMounted(async () => {
  	try {
    	await Promise.all([
			taskStore.fetchTasks(),
			meetingStore.fetchMeetings(),
			reminderStore.fetchReminders()
		])

		// 1分ごとにタスク、ミーティング、リマインダーを更新
		refreshInterval = setInterval(async () => {
			await Promise.all([
				taskStore.fetchTasks(),
				meetingStore.fetchMeetings(),
				reminderStore.fetchReminders()
			])
		}, 60000) // 60秒 = 1分
  	} catch (error) {
      	showNotification('データの読み込みに失敗しました', 'error')
  	}
})

onUnmounted(() => {
	if (refreshInterval) {
		clearInterval(refreshInterval)
	}
})

// タブボタンクリック時に全てのフォームを閉じる
const handleTabClick = async (tabValue) => {
	showCreateForm.value = false
	showMeetingForm.value = false
	showReminderForm.value = false

	// タスクタブから離れる時はアコーディオンを閉じる
	if (tabValue !== 'tasks') {
		taskStore.activeTaskId = null
	}

	tab.value = tabValue
	tabChangeCounter.value++ // タブ変更を通知

	// ミーティング/リマインダータブに切り替えた時に全データを再取得
	if (tabValue === 'meetings') {
		await meetingStore.fetchMeetings()
	} else if (tabValue === 'reminders') {
		await reminderStore.fetchReminders()
	}
}

// 新規タスクボタンクリック
const handleNewTask = () => {
	showMeetingForm.value = false
	showReminderForm.value = false
	tab.value = 'tasks'
	tabChangeCounter.value++ // タブ変更を通知
	showCreateForm.value = true
}

// 新規ミーティングボタンクリック
const handleNewMeeting = async () => {
	showCreateForm.value = false
	showReminderForm.value = false
	tab.value = 'meetings'
	tabChangeCounter.value++ // タブ変更を通知
	await meetingStore.fetchMeetings()
	showMeetingForm.value = true
}

// 新規リマインダーボタンクリック
const handleNewReminder = async () => {
	showCreateForm.value = false
	showMeetingForm.value = false
	tab.value = 'reminders'
	tabChangeCounter.value++ // タブ変更を通知
	await reminderStore.fetchReminders()
	showReminderForm.value = true
}

// 通知表示
const showNotification = (message, color = 'success') => {
	snackbar.value = {
		show: true,
		message,
		color
	}
}

// タスク作成フォームを閉じる
const handleFormClose = () => {
	showCreateForm.value = false
}

// ミーティングのリンクを開く
const openMeetingLink = async (meeting) => {
	if (meeting.location) {
		// URLにプロトコルが含まれていない場合はhttps://を追加
		let url = meeting.location
		if (!url.startsWith('http://') && !url.startsWith('https://')) {
			url = 'https://' + url
		}
		window.open(url, '_blank')
	}
	// リンクをクリックしたら参加済みとしてマーク
	try {
		await meetingStore.markAsAttended(meeting.id)
	} catch (error) {
		showNotification('ミーティングの更新に失敗しました', 'error')
	}
}

// ミーティング参加確認（チェックボタン用）
const handleMeetingCheck = async (meetingId) => {
	try {
		await meetingStore.markAsAttended(meetingId)
		showNotification('参加済みとしてマークしました', 'success')
	} catch (error) {
		showNotification('ミーティングの更新に失敗しました', 'error')
	}
}

// リマインダーのリンクを開く
const openReminderLink = (reminder) => {
	if (reminder.description) {
		// 説明からURLを抽出（http/httpsで始まる文字列、またはドメイン形式の文字列）
		const urlMatch = reminder.description.match(/(https?:\/\/[^\s]+)/)
		if (urlMatch) {
			window.open(urlMatch[0], '_blank')
		} else {
			// プロトコルがない場合、全体をURLとして扱う
			const potentialUrl = reminder.description.trim()
			if (potentialUrl) {
				let url = potentialUrl
				if (!url.startsWith('http://') && !url.startsWith('https://')) {
					url = 'https://' + url
				}
				window.open(url, '_blank')
			}
		}
	}
}

// リマインダーを非表示（削除）
const dismissReminder = async (reminderId) => {
	try {
		await reminderStore.deleteReminder(reminderId)
		showNotification('リマインダーを削除しました', 'success')
	} catch (error) {
		showNotification('リマインダーの削除に失敗しました', 'error')
	}
}

// エクスポート処理
const handleExport = async () => {
	try {
		const data = await exportService.exportData()
		const jsonStr = JSON.stringify(data, null, 2)
		const blob = new Blob([jsonStr], { type: 'application/json' })
		const url = URL.createObjectURL(blob)
		const a = document.createElement('a')

		const now = new Date()
		const timestamp = now.toISOString()
			.replace(/[-:]/g, '')
			.replace('T', '-')
			.substring(0, 15)
		a.href = url
		a.download = `task-control-export-${timestamp}.json`
		document.body.appendChild(a)
		a.click()
		document.body.removeChild(a)
		URL.revokeObjectURL(url)

		showNotification('データをエクスポートしました', 'success')
	} catch (error) {
		showNotification('エクスポートに失敗しました', 'error')
	}
}

// インポートダイアログを開く
const handleImportClick = () => {
	showImportDialog.value = true
}

// インポート実行
const executeImport = async () => {
	if (!selectedFile.value) return

	try {
		const fileContent = await selectedFile.value.text()
		const data = JSON.parse(fileContent)

		await exportService.importData(data, importMode.value)

		await Promise.all([
			taskStore.fetchTasks(),
			meetingStore.fetchMeetings(),
			reminderStore.fetchReminders()
		])

		showImportDialog.value = false
		selectedFile.value = null
		showNotification('データをインポートしました', 'success')
	} catch (error) {
		showNotification('インポートに失敗しました: ' + error.message, 'error')
	}
}
</script>

<template>
	<v-app>
		<!-- ヘッダー -->
		<v-app-bar color="primary" prominent>
			<v-app-bar-title>
				<v-icon class="mr-2">mdi-clipboard-check-outline</v-icon>
					Task Control
			</v-app-bar-title>

			<v-spacer />

			<!-- 新規作成ボタン群 -->
			<v-btn
				prepend-icon="mdi-plus"
				@click="handleNewTask"
				class="mr-2"
			>
				新規タスク
			</v-btn>
			<v-btn
				prepend-icon="mdi-calendar-plus"
				@click="handleNewMeeting"
				class="mr-2"
			>
				新規ミーティング
			</v-btn>
			<v-btn
				prepend-icon="mdi-bell-plus"
				@click="handleNewReminder"
				class="mr-2"
			>
				新規リマインダー
			</v-btn>

			<v-btn
				prepend-icon="mdi-download"
				@click="handleExport"
				class="mr-2"
			>
				エクスポート
			</v-btn>
			<v-btn
				prepend-icon="mdi-upload"
				@click="handleImportClick"
			>
				インポート
			</v-btn>
		</v-app-bar>

		<!-- メインコンテンツ -->
		<v-main>
			<!-- ミーティング通知 -->
			<v-banner
				v-for="meeting in meetingNotifications"
				:key="meeting.id"
				:color="meeting.type === 'upcoming' ? 'blue-lighten-4' : meeting.type === 'started' ? 'orange-lighten-4' : 'red-lighten-4'"
				:icon="meeting.type === 'upcoming' ? 'mdi-calendar-clock' : meeting.type === 'started' ? 'mdi-clock-alert' : 'mdi-help-circle'"
				class="mb-0"
				lines="one"
			>
				<template v-slot:text>
					<strong>{{ meeting.message }}:</strong> {{ meeting.title }}
				</template>
				<template v-slot:actions>
					<!-- 「会議へ」ボタン（upcoming と started の場合のみ、かつlocationがある場合） -->
					<v-btn
						v-if="(meeting.type === 'upcoming' || meeting.type === 'started') && meeting.location"
						color="primary"
						variant="text"
						@click="openMeetingLink(meeting)"
					>
						会議へ
					</v-btn>
					<!-- チェックボタン（missed の場合） -->
					<v-btn
						v-if="meeting.type === 'missed'"
						color="primary"
						variant="text"
						prepend-icon="mdi-check"
						@click="handleMeetingCheck(meeting.id)"
					>
						参加済みにする
					</v-btn>
				</template>
			</v-banner>

			<!-- 時間になったリマインダー通知 -->
			<v-banner
				v-for="reminder in dueReminders"
				:key="reminder.id"
				color="orange-lighten-4"
				icon="mdi-bell-ring"
				class="mb-0"
				lines="one"
			>
				<template v-slot:text>
					<strong>{{ reminder.title }}</strong>
				</template>
				<template v-slot:actions>
					<v-btn
						v-if="reminder.description"
						color="primary"
						variant="text"
						@click="openReminderLink(reminder)"
					>
						関連リンク
					</v-btn>
					<v-btn
						color="error"
						variant="text"
						@click="dismissReminder(reminder.id)"
					>
						削除
					</v-btn>
				</template>
			</v-banner>

			<!-- タスク期限通知バナー -->
			<v-banner
				v-for="task in taskDeadlineNotifications"
				:key="'task-deadline-' + task.id"
				:color="task.color"
				:icon="task.icon"
				class="mb-0"
				lines="one"
			>
				<template v-slot:text>
					<strong>{{ task.message }}:</strong> {{ task.title }}
				</template>
				<template v-slot:actions>
					<v-btn
						color="primary"
						variant="text"
						@click="() => { tab = 'tasks'; taskStore.setActiveTask(task.id) }"
					>
						確認
					</v-btn>
				</template>
			</v-banner>

			<v-container>
				<!-- タスク作成フォーム -->
				<TaskForm
					:show="showCreateForm"
					@close="handleFormClose"
				/>

				<!-- タブ: タスク / ミーティング / リマインダー / 完了済み -->
				<v-tabs v-model="tab" color="primary" class="mb-4">
					<v-tab value="tasks" @click="handleTabClick('tasks')">
						<v-icon class="mr-2">mdi-clipboard-check-outline</v-icon>
						タスク ({{ activeTasks.length }})
					</v-tab>
					<v-tab value="meetings" @click="handleTabClick('meetings')">
						<v-icon class="mr-2">mdi-calendar-clock</v-icon>
						ミーティング ({{ allMeetings.length }})
					</v-tab>
					<v-tab value="reminders" @click="handleTabClick('reminders')">
						<v-icon class="mr-2">mdi-bell-outline</v-icon>
						リマインダー ({{ allReminders.length }})
					</v-tab>
					<v-tab value="completed" @click="handleTabClick('completed')">
						<v-icon class="mr-2">mdi-check-circle</v-icon>
						完了済み ({{ completedTasks.length }})
					</v-tab>
				</v-tabs>

				<!-- タブコンテンツ -->
				<v-window v-model="tab">
					<!-- タスクタブ -->
					<v-window-item value="tasks">
						<TaskList
							:tasks="activeTasks"
							:loading="loading"
						/>
					</v-window-item>

					<!-- ミーティングタブ -->
					<v-window-item value="meetings">
						<MeetingList
							:meetings="allMeetings"
							:auto-open="showMeetingForm"
							:hide-add-button="true"
							:reset-key="tabChangeCounter"
							@form-closed="showMeetingForm = false"
						/>
					</v-window-item>

					<!-- リマインダータブ -->
					<v-window-item value="reminders">
						<ReminderList
							:reminders="allReminders"
							:auto-open="showReminderForm"
							:hide-add-button="true"
							:reset-key="tabChangeCounter"
							@form-closed="showReminderForm = false"
						/>
					</v-window-item>

					<!-- 完了済みタブ -->
					<v-window-item value="completed">
						<TaskList
							:tasks="completedTasks"
							:loading="loading"
						/>
					</v-window-item>
				</v-window>
			</v-container>
		</v-main>

		<!-- 通知スナックバー -->
		<v-snackbar
			v-model="snackbar.show"
			:color="snackbar.color"
			:timeout="3000"
			>
			{{ snackbar.message }}
		</v-snackbar>

		<!-- インポートダイアログ -->
		<v-dialog v-model="showImportDialog" max-width="500px">
			<v-card>
				<v-card-title>データインポート</v-card-title>
				<v-card-text>
					<v-file-input
						v-model="selectedFile"
						label="JSONファイルを選択"
						accept="application/json"
						prepend-icon="mdi-file-document"
						show-size
						class="mb-4"
					/>

					<v-select
						v-model="importMode"
						:items="[
							{ title: 'マージ（新規のみ追加）', value: 'merge' },
							{ title: '更新（既存を上書き）', value: 'update' },
							{ title: '置換（全削除して置換）', value: 'replace' }
						]"
						label="インポートモード"
						density="compact"
						variant="outlined"
					/>

					<v-alert v-if="importMode === 'replace'" type="warning" density="compact" class="mt-4">
						注意: 既存の全データが削除されます
					</v-alert>
				</v-card-text>

				<v-card-actions>
					<v-spacer />
					<v-btn variant="text" @click="showImportDialog = false">キャンセル</v-btn>
					<v-btn color="primary" variant="text" @click="executeImport" :disabled="!selectedFile">
						インポート
					</v-btn>
				</v-card-actions>
			</v-card>
		</v-dialog>
	</v-app>
</template>
