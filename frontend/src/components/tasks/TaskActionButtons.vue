<template>
	<div class="task-action-buttons">
		<!-- Mark Task Done - Always at top -->
		<XButton
			v-shortcut="'t'"
			:class="{'is-success': !task.done}"
			:shadow="task.done"
			class="is-outlined has-no-border"
			icon="check-double"
			variant="secondary"
			@click="$emit('toggleTaskDone')"
		>
			{{ task.done ? $t('task.detail.undone') : $t('task.detail.done') }}
		</XButton>

		<!-- Normal Mode - Structured with sections -->
		<div
			v-if="!isCustomizeMode"
			class="action-buttons-container"
		>
			<template
				v-for="element in orderedActions"
				:key="element.id"
			>
				<div 
					class="action-button-item"
					:class="{ 'is-disabled': !canWrite && element.requiresWrite }"
				>
					<!-- Task Subscription -->
					<TaskSubscription
						v-if="element.id === 'subscription'"
						entity="task"
						:entity-id="task.id"
						:model-value="task.subscription"
						@update:modelValue="sub => $emit('updateSubscription', sub)"
					/>
					
					<!-- Favorite -->
					<XButton
						v-else-if="element.id === 'favorite'"
						v-shortcut="'s'"
						variant="secondary"
						:icon="task.isFavorite ? 'star' : ['far', 'star']"
						@click="$emit('toggleFavorite')"
					>
						{{
							task.isFavorite ? $t('task.detail.actions.unfavorite') : $t('task.detail.actions.favorite')
						}}
					</XButton>
					
					<!-- Organization Section -->
					<span
						v-else-if="element.id === 'organization'"
						class="action-heading"
					>
						{{ $t('task.detail.organization') }}
					</span>
					
					<!-- Labels -->
					<XButton
						v-else-if="element.id === 'labels'"
						v-shortcut="'l'"
						variant="secondary"
						icon="tags"
						@click="$emit('setFieldActive', 'labels')"
					>
						{{ $t('task.detail.actions.label') }}
					</XButton>
					
					<!-- Priority -->
					<XButton
						v-else-if="element.id === 'priority'"
						v-shortcut="'p'"
						variant="secondary"
						icon="exclamation-circle"
						@click="$emit('setFieldActive', 'priority')"
					>
						{{ $t('task.detail.actions.priority') }}
					</XButton>
					
					<!-- Percent Done -->
					<XButton
						v-else-if="element.id === 'percentDone'"
						variant="secondary"
						icon="percent"
						@click="$emit('setFieldActive', 'percentDone')"
					>
						{{ $t('task.detail.actions.percentDone') }}
					</XButton>
					
					<!-- Color -->
					<XButton
						v-else-if="element.id === 'color'"
						v-shortcut="'c'"
						variant="secondary"
						icon="fill-drip"
						:icon-color="color"
						@click="$emit('setFieldActive', 'color')"
					>
						{{ $t('task.detail.actions.color') }}
					</XButton>
					
					<!-- Management Section -->
					<span
						v-else-if="element.id === 'management'"
						class="action-heading"
					>
						{{ $t('task.detail.management') }}
					</span>
					
					<!-- Assignees -->
					<XButton
						v-else-if="element.id === 'assignees'"
						v-shortcut="'a'"
						v-cy="'taskDetail.assign'"
						variant="secondary"
						icon="users"
						@click="$emit('setFieldActive', 'assignees')"
					>
						{{ $t('task.detail.actions.assign') }}
					</XButton>
					
					<!-- Attachments -->
					<XButton
						v-else-if="element.id === 'attachments'"
						v-shortcut="'f'"
						variant="secondary"
						icon="paperclip"
						@click="$emit('setFieldActive', 'attachments')"
					>
						{{ $t('task.detail.actions.attachments') }}
					</XButton>
					
					<!-- Related Tasks -->
					<XButton
						v-else-if="element.id === 'relatedTasks'"
						v-shortcut="'r'"
						variant="secondary"
						icon="sitemap"
						@click="$emit('setRelatedTasksActive')"
					>
						{{ $t('task.detail.actions.relatedTasks') }}
					</XButton>
					
					<!-- Move Project -->
					<XButton
						v-else-if="element.id === 'moveProject'"
						v-shortcut="'m'"
						variant="secondary"
						icon="list"
						@click="$emit('setFieldActive', 'moveProject')"
					>
						{{ $t('task.detail.actions.moveProject') }}
					</XButton>
					
					<!-- Date and Time Section -->
					<span
						v-else-if="element.id === 'dateAndTime'"
						class="action-heading"
					>
						{{ $t('task.detail.dateAndTime') }}
					</span>
					
					<!-- Due Date -->
					<XButton
						v-else-if="element.id === 'dueDate'"
						v-shortcut="'d'"
						variant="secondary"
						icon="calendar"
						@click="$emit('setFieldActive', 'dueDate')"
					>
						{{ $t('task.detail.actions.dueDate') }}
					</XButton>
					
					<!-- Start Date -->
					<XButton
						v-else-if="element.id === 'startDate'"
						variant="secondary"
						icon="play"
						@click="$emit('setFieldActive', 'startDate')"
					>
						{{ $t('task.detail.actions.startDate') }}
					</XButton>
					
					<!-- End Date -->
					<XButton
						v-else-if="element.id === 'endDate'"
						variant="secondary"
						icon="stop"
						@click="$emit('setFieldActive', 'endDate')"
					>
						{{ $t('task.detail.actions.endDate') }}
					</XButton>
					
					<!-- Reminders -->
					<XButton
						v-else-if="element.id === 'reminders'"
						v-shortcut="'Alt+r'"
						variant="secondary"
						:icon="['far', 'clock']"
						@click="$emit('setFieldActive', 'reminders')"
					>
						{{ $t('task.detail.actions.reminders') }}
					</XButton>
					
					<!-- Repeat After -->
					<XButton
						v-else-if="element.id === 'repeatAfter'"
						variant="secondary"
						icon="history"
						@click="$emit('setFieldActive', 'repeatAfter')"
					>
						{{ $t('task.detail.actions.repeatAfter') }}
					</XButton>
					
					<!-- Delete -->
					<XButton
						v-else-if="element.id === 'delete'"
						v-shortcut="'Shift+Delete'"
						icon="trash-alt"
						:shadow="false"
						class="is-danger is-outlined has-no-border"
						@click="$emit('showDeleteModal')"
					>
						{{ $t('task.detail.actions.delete') }}
					</XButton>
				</div>
			</template>
		</div>

		<!-- Customize Mode - Draggable actions only -->
		<div
			v-else
			class="customize-mode"
		>
			<p class="customize-instruction">
				{{ $t('task.detail.actions.customizeInstruction') }}
			</p>
			
			<draggable
				v-model="draggableActions"
				item-key="id"
				class="action-buttons-container"
				handle=".drag-handle"
				@end="onDragEnd"
			>
				<template #item="{ element }">
					<div class="action-button-item draggable-item">
						<div 
							class="drag-handle"
							title="Drag to reorder"
						>
							<Icon icon="grip-lines" />
						</div>
						<span class="action-name">{{ getActionDisplayName(element.id) }}</span>
					</div>
				</template>
			</draggable>
		</div>

		<!-- Customize Order Toggle -->
		<div class="customize-actions">
			<XButton
				variant="tertiary"
				:icon="isCustomizeMode ? 'save' : 'cog'"
				class="customize-button"
				@click="toggleCustomizeMode"
			>
				{{ isCustomizeMode ? $t('task.detail.actions.saveOrder') : $t('task.detail.actions.customizeOrder') }}
			</XButton>
		</div>
	</div>
</template>

<script setup lang="ts">
import {computed, ref, watch} from 'vue'
import {useI18n} from 'vue-i18n'
import draggable from 'zhyswan-vuedraggable'

import BaseButton from '@/components/base/BaseButton.vue'
import Subscription from '@/components/misc/Subscription.vue'
import PercentDoneSelect from '@/components/tasks/partials/PercentDoneSelect.vue'
import EditAssignees from '@/components/tasks/partials/EditAssignees.vue'
import EditLabels from '@/components/tasks/partials/EditLabels.vue'
import TaskPriority from '@/components/tasks/partials/TaskPriority.vue'

import {useAuthStore} from '@/stores/auth'

const props = defineProps<{
	task: ITask
	canWrite: boolean
	color: string
}>()

const emit = defineEmits<{
	toggleTaskDone: []
	updateSubscription: [sub: any]
	toggleFavorite: []
	setFieldActive: [field: string]
	setRelatedTasksActive: []
	showDeleteModal: []
	updateActionOrder: [order: string[]]
}>()

const {t} = useI18n({useScope: 'global'})
const authStore = useAuthStore()

const isCustomizeMode = ref(false)

// All possible actions with their metadata
const allActionDefinitions = [
	{ id: 'subscription', requiresWrite: true },
	{ id: 'favorite', requiresWrite: true },
	{ id: 'organization', isSection: true },
	{ id: 'labels', requiresWrite: true },
	{ id: 'priority', requiresWrite: true },
	{ id: 'percentDone', requiresWrite: true },
	{ id: 'color', requiresWrite: true },
	{ id: 'management', isSection: true },
	{ id: 'assignees', requiresWrite: true },
	{ id: 'attachments', requiresWrite: true },
	{ id: 'relatedTasks', requiresWrite: true },
	{ id: 'moveProject', requiresWrite: true },
	{ id: 'dateAndTime', isSection: true },
	{ id: 'dueDate', requiresWrite: true },
	{ id: 'startDate', requiresWrite: true },
	{ id: 'endDate', requiresWrite: true },
	{ id: 'reminders', requiresWrite: true },
	{ id: 'repeatAfter', requiresWrite: true },
	{ id: 'delete', requiresWrite: true },
]

// For draggable - when in customize mode, work with non-section items only
const draggableActions = ref([])

// Get the current order from user settings or use default
const orderedActions = computed(() => {
	const userOrder = authStore.settings.frontendSettings.taskActionOrder
	
	if (!userOrder || userOrder.length === 0) {
		return allActionDefinitions
	}
	
	// Build the ordered list based on user preferences
	const result = []
	
	// Add subscription and favorite first
	const basicActions = ['subscription', 'favorite']
	for (const actionId of basicActions) {
		const action = allActionDefinitions.find(a => a.id === actionId)
		if (action && userOrder.includes(actionId)) {
			result.push(action)
		}
	}
	
	// Organization section
	result.push({ id: 'organization', isSection: true })
	const orgActions = ['labels', 'priority', 'percentDone', 'color']
	for (const actionId of orgActions) {
		const action = allActionDefinitions.find(a => a.id === actionId)
		if (action && userOrder.includes(actionId)) {
			result.push(action)
		}
	}
	
	// Management section
	result.push({ id: 'management', isSection: true })
	const mgmtActions = ['assignees', 'attachments', 'relatedTasks', 'moveProject']
	for (const actionId of mgmtActions) {
		const action = allActionDefinitions.find(a => a.id === actionId)
		if (action && userOrder.includes(actionId)) {
			result.push(action)
		}
	}
	
	// Date and Time section
	result.push({ id: 'dateAndTime', isSection: true })
	const dateActions = ['dueDate', 'startDate', 'endDate', 'reminders', 'repeatAfter']
	for (const actionId of dateActions) {
		const action = allActionDefinitions.find(a => a.id === actionId)
		if (action && userOrder.includes(actionId)) {
			result.push(action)
		}
	}
	
	// Add remaining actions
	for (const action of allActionDefinitions) {
		if (!action.isSection && !result.find(a => a.id === action.id) && userOrder.includes(action.id)) {
			result.push(action)
		}
	}
	
	return result
})

function initializeDraggableActions() {
	draggableActions.value = orderedActions.value.filter(action => !action.isSection)
}

function toggleCustomizeMode() {
	if (isCustomizeMode.value) {
		// Save the new order
		const newOrder = draggableActions.value.map(action => action.id)
		emit('updateActionOrder', newOrder)
		isCustomizeMode.value = false
	} else {
		// Initialize draggable actions when entering customize mode
		initializeDraggableActions()
		isCustomizeMode.value = true
	}
}

function onDragEnd() {
	// The draggableActions array is automatically updated by the draggable component
}

function getActionDisplayName(actionId: string): string {
	const actionDisplayNames = {
		subscription: t('task.subscription.subscribe'),
		favorite: t('task.detail.actions.favorite'),
		labels: t('task.detail.actions.label'),
		priority: t('task.detail.actions.priority'),
		percentDone: t('task.detail.actions.percentDone'),
		color: t('task.detail.actions.color'),
		assignees: t('task.detail.actions.assign'),
		attachments: t('task.detail.actions.attachments'),
		relatedTasks: t('task.detail.actions.relatedTasks'),
		moveProject: t('task.detail.actions.moveProject'),
		dueDate: t('task.detail.actions.dueDate'),
		startDate: t('task.detail.actions.startDate'),
		endDate: t('task.detail.actions.endDate'),
		reminders: t('task.detail.actions.reminders'),
		repeatAfter: t('task.detail.actions.repeatAfter'),
		delete: t('task.detail.actions.delete'),
	}
	
	return actionDisplayNames[actionId] || actionId
}
</script>

<style scoped>
.customize-section {
	border: 1px solid var(--grey-300);
	border-radius: 4px;
	padding: 0.5rem;
	margin-bottom: 0.5rem;
	background: var(--grey-50);
}

.customize-section h4 {
	margin: 0 0 0.5rem 0;
	color: var(--grey-700);
	font-size: 0.875rem;
	font-weight: 600;
}

.draggable-item {
	background: white;
	border: 1px solid var(--grey-200);
	border-radius: 4px;
	padding: 0.5rem;
	margin-bottom: 0.25rem;
	cursor: move;
	display: flex;
	align-items: center;
	transition: all 0.2s ease;
}

.draggable-item:hover {
	border-color: var(--primary);
	box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.draggable-item.sortable-ghost {
	opacity: 0.4;
	background: var(--primary-light);
}

.draggable-item.sortable-chosen {
	background: var(--primary-light);
	border-color: var(--primary);
}

.customize-controls {
	display: flex;
	gap: 0.5rem;
	margin-top: 1rem;
	padding-top: 1rem;
	border-top: 1px solid var(--grey-200);
}

.customize-instruction {
	color: var(--grey-600);
	font-size: 0.875rem;
	margin-bottom: 1rem;
	font-style: italic;
}
</style>
