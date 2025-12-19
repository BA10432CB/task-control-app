<script setup>
import { ref, computed, onMounted } from 'vue'
import { useTaskStore } from '@/stores/taskStore'
import TaskForm from '@/components/TaskForm.vue'
import TaskList from '@/components/TaskList.vue'

const taskStore = useTaskStore()

// タブ
const tab = ref('active')

// タスク作成フォーム表示
const showCreateForm = ref(false)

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


onMounted(async () => {
  	try {
    	await taskStore.fetchTasks()
  	} catch (error) {
      	showNotification('タスクの読み込みに失敗しました', 'error')
  	}
})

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

		<!-- 新規タスクボタン -->
			<v-btn
				prepend-icon="mdi-plus"
				@click="showCreateForm = !showCreateForm"
			>
				新規タスク
			</v-btn>
		</v-app-bar>

		<!-- メインコンテンツ -->
		<v-main>
			<v-container>
				<!-- タスク作成フォーム -->
				<TaskForm
					:show="showCreateForm"
					@close="handleFormClose"
				/>

				<!-- タブ: アクティブ / 完了済み -->
				<v-tabs v-model="tab" color="primary" class="mb-4">
					<v-tab value="active">
						<v-icon class="mr-2">mdi-progress-clock</v-icon>
						アクティブ ({{ activeTasks.length }})
					</v-tab>
					<v-tab value="completed">
						<v-icon class="mr-2">mdi-check-circle</v-icon>
						完了済み ({{ completedTasks.length }})
					</v-tab>
				</v-tabs>

				<!-- タブコンテンツ -->
				<v-window v-model="tab">
					<!-- アクティブタスク -->
					<v-window-item value="active">
						<TaskList
							:tasks="activeTasks"
							:loading="loading"
						/>
					</v-window-item>

					<!-- 完了済みタスク -->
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
	</v-app>
</template>
