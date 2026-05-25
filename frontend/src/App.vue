<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'

interface Item {
  id: number
  name: string
  reason: string
  status: string
  disabled: boolean
}

const items = ref<Item[]>([])
const selectedIds = ref<number[]>([])
const isModalOpen = ref(false)
const modalReason = ref('')
const currentAction = ref<'approve' | 'reject'>('approve')

const loadData = async () => {
  try {
    const response = await fetch('http://localhost:8080/api/data')
    items.value = await response.json()
  } catch (error) {
    console.error('Error loading data:', error)
  }
}

const toggleSelection = (item: Item) => {
  if (item.status !== 'รออนุมัติ') return
  
  const index = selectedIds.value.indexOf(item.id)
  if (index > -1) {
    selectedIds.value.splice(index, 1)
  } else {
    selectedIds.value.push(item.id)
  }
}

const isAllSelected = computed(() => {
  const selectable = items.value.filter(i => i.status === 'รออนุมัติ')
  return selectable.length > 0 && selectable.every(i => selectedIds.value.includes(i.id))
})

const toggleSelectAll = () => {
  if (isAllSelected.value) {
    selectedIds.value = []
  } else {
    selectedIds.value = items.value
      .filter(i => i.status === 'รออนุมัติ')
      .map(i => i.id)
  }
}

const openModal = (action: 'approve' | 'reject') => {
  if (selectedIds.value.length === 0) {
    alert(`กรุณาเลือกรายการที่ต้องการ${action === 'approve' ? 'อนุมัติ' : 'ไม่อนุมัติ'}`)
    return
  }
  currentAction.value = action
  isModalOpen.value = true
  modalReason.value = ''
}

const closeModal = () => {
  isModalOpen.value = false
}

const submitAction = async () => {
  const status = currentAction.value === 'approve' ? 'อนุมัติ' : 'ไม่อนุมัติ'
  try {
    const response = await fetch('http://localhost:8080/api/update-status', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({
        ids: selectedIds.value,
        reason: modalReason.value,
        status: status
      }),
    })

    if (response.ok) {
      await loadData()
      selectedIds.value = []
      closeModal()
    } else {
      alert('เกิดข้อผิดพลาดในการอัปเดตสถานะ')
    }
  } catch (error) {
    console.error('Error updating status:', error)
  }
}

onMounted(() => {
  loadData()
})
</script>

<template>
  <div class="container">
    <div class="action-bar">
      <button class="btn btn-approve" @click="openModal('approve')">อนุมัติ</button>
      <button class="btn btn-reject" @click="openModal('reject')">ไม่อนุมัติ</button>
    </div>

    <table>
      <thead>
        <tr>
          <th @click="toggleSelectAll" style="cursor: pointer;">
            <div :class="['checkbox', { selected: isAllSelected }]"></div>
          </th>
          <th>รายการ</th>
          <th>เหตุผล</th>
          <th>สถานะเอกสาร</th>
        </tr>
      </thead>

      <tbody>
        <tr v-for="item in items" :key="item.id">
          <td @click="toggleSelection(item)" style="cursor: pointer;">
            <div :class="['checkbox', { 
              disabled: item.status !== 'รออนุมัติ', 
              selected: selectedIds.includes(item.id) 
            }]"></div>
          </td>
          <td>{{ item.name }}</td>
          <td>{{ item.reason }}</td>
          <td>{{ item.status }}</td>
        </tr>
      </tbody>
    </table>

    <!-- Modal -->
    <div v-if="isModalOpen" class="modal-overlay">
      <div class="modal-content">
        <h3>ยืนยันการ{{ currentAction === 'approve' ? 'อนุมัติ' : 'ไม่อนุมัติ' }}</h3>
        <textarea 
          v-model="modalReason" 
          :placeholder="`ระบุเหตุผลการ${currentAction === 'approve' ? 'อนุมัติ' : 'ไม่อนุมัติ'}...`"
          rows="4"
        ></textarea>
        <div class="modal-actions">
          <button 
            :class="['btn', currentAction === 'approve' ? 'btn-approve' : 'btn-reject']" 
            @click="submitAction"
          >
            {{ currentAction === 'approve' ? 'อนุมัติ' : 'ไม่อนุมัติ' }}
          </button>
          <button class="btn btn-cancel" @click="closeModal">ยกเลิก</button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.container {
  font-family: Tahoma, sans-serif;
  background: #dcdcdc;
  padding: 20px;
  min-height: 100vh;
}

.action-bar {
  margin-bottom: 10px;
}

.btn {
  border: none;
  color: #fff;
  padding: 8px 18px;
  font-size: 14px;
  font-weight: bold;
  border-radius: 4px;
  cursor: pointer;
  margin-right: 10px;
}

.btn-approve {
  background: #16b34a;
}

.btn-reject {
  background: #f01616;
}

.btn-cancel {
  background: #777;
}

table {
  width: 600px;
  border-collapse: collapse;
  background: #e6e6e6;
}

th, td {
  border: 1px solid #333;
  padding: 8px;
  text-align: center;
  font-size: 14px;
}

th {
  background: #0070b8;
  color: #000;
  font-weight: bold;
}

th:first-child,
td:first-child {
  width: 40px;
}

.checkbox {
  width: 18px;
  height: 18px;
  border: 1px solid #777;
  background: #fff;
  margin: auto;
  position: relative;
}

.checkbox.selected::after {
  content: '✓';
  color: #16b34a;
  font-weight: bold;
  position: absolute;
  top: -2px;
  left: 2px;
}

.checkbox.disabled {
  background: #b5b5b5;
  cursor: not-allowed;
}

/* Modal Styles */
.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  justify-content: center;
  align-items: center;
}

.modal-content {
  background: #fff;
  padding: 20px;
  border-radius: 8px;
  width: 400px;
  box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
}

.modal-content h3 {
  margin-top: 0;
}

.modal-content textarea {
  width: 100%;
  margin: 10px 0;
  padding: 8px;
  box-sizing: border-box;
  font-family: inherit;
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
}
</style>
