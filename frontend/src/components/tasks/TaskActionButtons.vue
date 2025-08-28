<template>
	<div class="task-action-buttons">
		<!-- Mark Task Done - Always at top -->
		<BaseButton
			v-shortcut="'t'"
			:class="{'is-success': !task.done}"
			:shadow="task.done"
			class="is-outlined has-no-border"
			icon="check-double"
			variant="secondary"
			@click="$emit('toggleTaskDone')"
		>
			{{ task.done ? $t('task.detail.undone') : $t('task.detail.done') }}
		</BaseButton>

		<!-- Action Buttons organized by sections that move as groups -->
		<div class="action-buttons-container">
			<!-- Pre-section items (subscription, favorite) -->
			<div class="section-group" data-section="pre">
				<draggable
					v-model="preSectionItems"
					item-key="id"
					class="section-items"
					handle=".drag-handle"
					group="pre-actions"
					@end="onItemDragEnd('pre', $event)"
				>
					<template #item="{ element }">
						<div 
							class="action-button-item"
							:class="{ 'is-disabled': !canWrite && element.requiresWrite }"
						>
							<div 
								class="drag-handle"
								title="Drag to reorder within section"
							>
								<Icon icon="grip-lines" />
							</div>
							
							<!-- Task Subscription -->
							<TaskSubscription
								v-if="element.id === 'subscription'"
								entity="task"
								:entity-id="task.id"
								:model-value="task.subscription"
								@update:modelValue="sub => $emit('updateSubscription', sub)"
							/>
							
							<!-- Favorite -->
							<BaseButton
								v-else-if="element.id === 'favorite'"
								v-shortcut="'s'"
								variant="secondary"
								:icon="task.isFavorite ? 'star' : ['far', 'star']"
								@click="$emit('toggleFavorite')"
							>
								{{
									task.isFavorite ? $t('task.detail.actions.unfavorite') : $t('task.detail.actions.favorite')
								}}
							</BaseButton>
						</div>
					</template>
				</draggable>
			</div>
			
			<!-- Draggable sections -->
			<draggable
				v-model="sectionsWithItems"
				item-key="id"
				class="sections-container"
				handle=".section-drag-handle"
				group="sections"
				@end="onSectionDragEnd"
			>
				<template #item="{ element }">
					<div class="section-group" :data-section="element.id">
						<!-- Section Header -->
						<div class="section-header-container">
							<div 
								class="section-drag-handle"
								title="Drag to reorder entire section"
							>
								<Icon icon="grip-lines" />
							</div>
							<span class="action-heading">
								{{ getSectionTitle(element.id) }}
							</span>
						</div>
						
						<!-- Section Items -->
						<draggable
							v-model="element.items"
							item-key="id"
							class="section-items"
							handle=".drag-handle"
							:group="`${element.id}-actions`"
							@end="onItemDragEnd(element.id, $event)"
						>
							<template #item="{ element: item }">
								<div 
									class="action-button-item"
									:class="{ 'is-disabled': !canWrite && item.requiresWrite }"
								>
									<div 
										class="drag-handle"
										title="Drag to reorder within section"
									>
										<Icon icon="grip-lines" />
									</div>
									
									<!-- Labels -->
									<BaseButton
										v-if="item.id === 'labels'"
										v-shortcut="'l'"
										variant="secondary"
										icon="tags"
										@click="$emit('setFieldActive', 'labels')"
									>
										{{ $t('task.detail.actions.label') }}
									</BaseButton>
									
									<!-- Priority -->
									<BaseButton
										v-else-if="item.id === 'priority'"
										v-shortcut="'p'"
										variant="secondary"
										icon="exclamation-circle"
										@click="$emit('setFieldActive', 'priority')"
									>
										{{ $t('task.detail.actions.priority') }}
									</BaseButton>
									
									<!-- Percent Done -->
									<BaseButton
										v-else-if="item.id === 'percentDone'"
										variant="secondary"
										icon="percent"
										@click="$emit('setFieldActive', 'percentDone')"
									>
										{{ $t('task.detail.actions.percentDone') }}
									</BaseButton>
									
									<!-- Color -->
									<BaseButton
										v-else-if="item.id === 'color'"
										v-shortcut="'c'"
										variant="secondary"
										icon="fill-drip"
										:icon-color="color"
										@click="$emit('setFieldActive', 'color')"
									>
										{{ $t('task.detail.actions.color') }}
									</BaseButton>
									
									<!-- Assignees -->
									<BaseButton
										v-else-if="item.id === 'assignees'"
										v-shortcut="'a'"
										v-cy="'taskDetail.assign'"
										variant="secondary"
										icon="users"
										@click="$emit('setFieldActive', 'assignees')"
									>
										{{ $t('task.detail.actions.assign') }}
									</BaseButton>
									
									<!-- Attachments -->
									<BaseButton
										v-else-if="item.id === 'attachments'"
										v-shortcut="'f'"
										variant="secondary"
										icon="paperclip"
										@click="$emit('setFieldActive', 'attachments')"
									>
										{{ $t('task.detail.actions.attachments') }}
									</BaseButton>
									
									<!-- Related Tasks -->
									<BaseButton
										v-else-if="item.id === 'relatedTasks'"
										v-shortcut="'r'"
										variant="secondary"
										icon="sitemap"
										@click="$emit('setRelatedTasksActive')"
									>
										{{ $t('task.detail.actions.relatedTasks') }}
									</BaseButton>
									
									<!-- Move Project -->
									<BaseButton
										v-else-if="item.id === 'moveProject'"
										v-shortcut="'m'"
										variant="secondary"
										icon="list"
										@click="$emit('setFieldActive', 'moveProject')"
									>
										{{ $t('task.detail.actions.moveProject') }}
									</BaseButton>
									
									<!-- Due Date -->
									<BaseButton
										v-else-if="item.id === 'dueDate'"
										v-shortcut="'d'"
										variant="secondary"
										icon="calendar"
										@click="$emit('setFieldActive', 'dueDate')"
									>
										{{ $t('task.detail.actions.dueDate') }}
									</BaseButton>
									
									<!-- Start Date -->
									<BaseButton
										v-else-if="item.id === 'startDate'"
										variant="secondary"
										icon="play"
										@click="$emit('setFieldActive', 'startDate')"
									>
										{{ $t('task.detail.actions.startDate') }}
									</BaseButton>
									
									<!-- End Date -->
									<BaseButton
										v-else-if="item.id === 'endDate'"
										variant="secondary"
										icon="stop"
										@click="$emit('setFieldActive', 'endDate')"
									>
										{{ $t('task.detail.actions.endDate') }}
									</BaseButton>
									
									<!-- Reminders -->
									<BaseButton
										v-else-if="item.id === 'reminders'"
										v-shortcut="'Alt+r'"
										variant="secondary"
										:icon="['far', 'clock']"
										@click="$emit('setFieldActive', 'reminders')"
									>
										{{ $t('task.detail.actions.reminders') }}
									</BaseButton>
									
									<!-- Repeat After -->
									<BaseButton
										v-else-if="item.id === 'repeatAfter'"
										variant="secondary"
										icon="history"
										@click="$emit('setFieldActive', 'repeatAfter')"
									>
										{{ $t('task.detail.actions.repeatAfter') }}
									</BaseButton>
								</div>
							</template>
						</draggable>
					</div>
				</template>
			</draggable>
		</div>

		<!-- Delete Button - Fixed at Bottom (not draggable) -->
		<div class="action-button-item delete-button-fixed">
			<BaseButton
				v-shortcut="'Shift+Delete'"
				icon="trash-alt"
				:shadow="false"
				class="is-danger is-outlined has-no-border"
				:disabled="!canWrite"
				@click="$emit('showDeleteModal')"
			>
				{{ $t('task.detail.actions.delete') }}
			</BaseButton>
		</div>

		<!-- Reset to Default Order -->
		<BaseButton
			variant="tertiary"
			icon="undo"
			class="reset-order-button"
			@click="resetToDefaultOrder"
		>
			{{ $t('task.detail.actions.resetOrder') }}
		</BaseButton>
	</div>
</template>

<script setup lang="ts">
import {computed, ref, watch} from 'vue'
import {useI18n} from 'vue-i18n'
import draggable from 'zhyswan-vuedraggable'

import BaseButton from '@/components/base/BaseButton.vue'
import TaskSubscription from '@/components/misc/Subscription.vue'
import Icon from '@/components/misc/Icon'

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
	updateSectionOrder: [order: string[]]
}>()

const {t} = useI18n({useScope: 'global'})
const authStore = useAuthStore()

// Default section order and action order within sections
const defaultSectionOrder = ['pre', 'organization', 'management', 'dateAndTime']
const defaultActionOrder = [
	'subscription',
	'favorite',
	'labels',
	'priority',
	'percentDone',
	'color',
	'assignees',
	'attachments',
	'relatedTasks',
	'moveProject',
	'dueDate',
	'startDate',
	'endDate',
	'reminders',
	'repeatAfter'
	// delete is not included - it's fixed at the bottom
]

// All possible actions with their metadata (delete excluded from draggable)
const allActionDefinitions = [
	{ id: 'subscription', requiresWrite: true, section: 'pre' },
	{ id: 'favorite', requiresWrite: true, section: 'pre' },
	{ id: 'organization', isSection: true },
	{ id: 'labels', requiresWrite: true, section: 'organization' },
	{ id: 'priority', requiresWrite: true, section: 'organization' },
	{ id: 'percentDone', requiresWrite: true, section: 'organization' },
	{ id: 'color', requiresWrite: true, section: 'organization' },
	{ id: 'management', isSection: true },
	{ id: 'assignees', requiresWrite: true, section: 'management' },
	{ id: 'attachments', requiresWrite: true, section: 'management' },
	{ id: 'relatedTasks', requiresWrite: true, section: 'management' },
	{ id: 'moveProject', requiresWrite: true, section: 'management' },
	{ id: 'dateAndTime', isSection: true },
	{ id: 'dueDate', requiresWrite: true, section: 'dateAndTime' },
	{ id: 'startDate', requiresWrite: true, section: 'dateAndTime' },
	{ id: 'endDate', requiresWrite: true, section: 'dateAndTime' },
	{ id: 'reminders', requiresWrite: true, section: 'dateAndTime' },
	{ id: 'repeatAfter', requiresWrite: true, section: 'dateAndTime' },
	// delete is not included - it's fixed at the bottom
]

// Reactive data for sections and their items
const preSectionItems = ref([])
const sectionsWithItems = ref([])
const isDragging = ref(false)
const isUpdatingFromSave = ref(false)

// Section title mapping
function getSectionTitle(sectionId: string): string {
	switch (sectionId) {
		case 'organization':
			return t('task.detail.organization')
		case 'management':
			return t('task.detail.management')
		case 'dateAndTime':
			return t('task.detail.dateAndTime')
		default:
			return sectionId
	}
}

// Initialize sections and items from user preferences
function initializeSectionsAndItems() {
	// Get user preferences
	const userSettings = authStore.settings.frontendSettings || {}
	const userActionOrder = userSettings.taskActionOrder || defaultActionOrder
	const userSectionOrder = userSettings.taskSectionOrder || defaultSectionOrder
	
	console.log('=== INITIALIZATION DEBUG ===')
	console.log('User action order:', userActionOrder)
	console.log('User section order:', userSectionOrder)
	
	// Define section groups and their default items
	const sectionGroups = {
		pre: ['subscription', 'favorite'],
		organization: ['labels', 'priority', 'percentDone', 'color'],
		management: ['assignees', 'attachments', 'relatedTasks', 'moveProject'],
		dateAndTime: ['dueDate', 'startDate', 'endDate', 'reminders', 'repeatAfter']
	}
	
	// Helper function to get actions for a section in user order
	function getActionsForSection(sectionId) {
		const defaultItems = sectionGroups[sectionId] || []
		// Get user order for this section
		const userOrderForSection = userActionOrder.filter(id => defaultItems.includes(id))
		// Add any missing items in default order
		const missingItems = defaultItems.filter(id => !userOrderForSection.includes(id))
		const orderedItems = [...userOrderForSection, ...missingItems]
		
		// Convert to action objects
		return orderedItems.map(actionId => {
			const action = allActionDefinitions.find(a => a.id === actionId)
			return action || { id: actionId, requiresWrite: true, section: sectionId }
		})
	}
	
	// Initialize pre-section items (subscription, favorite)
	preSectionItems.value = getActionsForSection('pre')
	
	// Initialize sections with their items based on user order
	const sections = []
	for (const sectionId of userSectionOrder) {
		if (sectionId !== 'pre') { // Pre-section is handled separately
			sections.push({
				id: sectionId,
				items: getActionsForSection(sectionId)
			})
		}
	}
	
	// Add any missing sections
	for (const sectionId of defaultSectionOrder) {
		if (sectionId !== 'pre' && !userSectionOrder.includes(sectionId)) {
			sections.push({
				id: sectionId,
				items: getActionsForSection(sectionId)
			})
		}
	}
	
	sectionsWithItems.value = sections
	
	console.log('Pre-section items:', preSectionItems.value.map(i => i.id))
	console.log('Sections with items:', sectionsWithItems.value.map(s => ({ 
		section: s.id, 
		items: s.items.map(i => i.id) 
	})))
	console.log('=== END INITIALIZATION DEBUG ===')
}

// Handle section reordering (when section headers are dragged)
function onSectionDragEnd(event) {
	console.log('=== SECTION DRAG END ===')
	console.log('Sections reordered:', sectionsWithItems.value.map(s => s.id))
	
	const newSectionOrder = ['pre', ...sectionsWithItems.value.map(s => s.id)]
	console.log('New section order:', newSectionOrder)
	
	// Mark that we're updating from a save operation
	isUpdatingFromSave.value = true
	
	emit('updateSectionOrder', newSectionOrder)
	
	console.log('=== END SECTION DRAG END ===')
}

// Handle item reordering within a section
function onItemDragEnd(sectionId, event) {
	console.log(`=== ITEM DRAG END in ${sectionId} ===`)
	
	// Get the new order for all actions across all sections
	const newActionOrder = []
	
	// Add pre-section items
	newActionOrder.push(...preSectionItems.value.map(i => i.id))
	
	// Add items from all sections
	for (const section of sectionsWithItems.value) {
		newActionOrder.push(...section.items.map(i => i.id))
	}
	
	console.log('New action order:', newActionOrder)
	
	// Mark that we're updating from a save operation
	isUpdatingFromSave.value = true
	
	emit('updateActionOrder', newActionOrder)
	
	console.log('=== END ITEM DRAG END ===')
}

// Reset to default order
function resetToDefaultOrder() {
	// Reset to default orders
	const newActionOrder = [...defaultActionOrder]
	const newSectionOrder = [...defaultSectionOrder]
	
	emit('updateActionOrder', newActionOrder)
	emit('updateSectionOrder', newSectionOrder)
}

// Initialize on component mount
console.log('=== COMPONENT MOUNTING ===')
console.log('Initial authStore.settings:', authStore.settings)
console.log('Initial frontendSettings:', authStore.settings.frontendSettings)
console.log('Initial taskActionOrder:', authStore.settings.frontendSettings?.taskActionOrder)
console.log('Initial taskSectionOrder:', authStore.settings.frontendSettings?.taskSectionOrder)
initializeSectionsAndItems()
console.log('=== END COMPONENT MOUNTING ===')

// Watch for changes in user settings and reinitialize
watch(() => [
	authStore.settings.frontendSettings?.taskActionOrder,
	authStore.settings.frontendSettings?.taskSectionOrder
], ([newActionOrder, newSectionOrder], [oldActionOrder, oldSectionOrder]) => {
	console.log('=== WATCH TRIGGERED ===')
	console.log('New action order:', newActionOrder)
	console.log('Old action order:', oldActionOrder)
	console.log('New section order:', newSectionOrder)
	console.log('Old section order:', oldSectionOrder)
	console.log('Is updating from save?', isUpdatingFromSave.value)
	
	// Don't reinitialize when this update is from our own save
	if (isUpdatingFromSave.value) {
		console.log('Skipping reinitialization because this is from our own save')
		// Reset the flag after a short delay
		setTimeout(() => {
			isUpdatingFromSave.value = false
			console.log('Reset isUpdatingFromSave flag')
		}, 100)
		return
	}
	
	console.log('Reinitializing sections due to settings change')
	initializeSectionsAndItems()
	console.log('=== END WATCH ===')
}, { deep: true, immediate: false })
</script>

<style scoped>
.task-action-buttons {
	display: flex;
	flex-direction: column;
	gap: 0.5rem;
}

.action-buttons-container {
	display: flex;
	flex-direction: column;
	gap: 0;
}

.action-button-item {
	display: flex;
	align-items: center;
	gap: 0.25rem;
	position: relative;
	margin-bottom: 0.5rem;
}

.action-button-item.is-disabled {
	opacity: 0.6;
	pointer-events: none;
}

.action-button-item.is-section-item {
	margin-bottom: 0;
}

.section-header-container {
	display: flex;
	align-items: center;
	gap: 0.25rem;
	width: 100%;
	margin: 0.5rem 0;
}

.section-drag-handle {
	cursor: grab;
	padding: 0.25rem;
	color: var(--grey-400);
	display: flex;
	align-items: center;
	opacity: 0.3;
	transition: opacity 0.2s ease;
	font-size: 12px;
}

.section-header-container:hover .section-drag-handle {
	opacity: 0.7;
}

.section-drag-handle:hover {
	color: var(--grey-600);
	opacity: 1;
}

.section-drag-handle:active {
	cursor: grabbing;
}

.action-heading {
	text-transform: uppercase;
	color: var(--grey-700);
	font-size: 0.75rem;
	font-weight: 700;
	display: inline-block;
	flex: 1;
}

.drag-handle {
	cursor: grab;
	padding: 0.25rem;
	color: var(--grey-400);
	display: flex;
	align-items: center;
	margin-right: 0.25rem;
	opacity: 0.3;
	transition: opacity 0.2s ease;
	font-size: 12px;
}

.action-button-item:hover .drag-handle {
	opacity: 0.7;
}

.drag-handle:hover {
	color: var(--grey-600);
	opacity: 1;
}

.drag-handle:active {
	cursor: grabbing;
}

.reset-order-button {
	margin-top: 0.5rem;
	align-self: flex-start;
}

.delete-button-fixed {
	margin-top: 0.5rem;
	padding-top: 0.5rem;
	border-top: 1px solid var(--grey-200);
}

.delete-button-fixed .button {
	width: 100%;
	justify-content: flex-start;
}

/* Button styling to match original layout */
.action-button-item .button {
	width: 100%;
	justify-content: flex-start;
}

/* Sortable.js states */
.action-button-item.sortable-ghost {
	opacity: 0.4;
}

.action-button-item.sortable-chosen .drag-handle {
	opacity: 1;
	color: var(--primary);
}

.action-button-item.sortable-drag {
	opacity: 1;
	transform: rotate(2deg);
}
</style>
