<template>
  <div class="space-y-6">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4 border-b border-gray-200 pb-4">
      <div>
        <h2 class="text-2xl font-bold text-[#003366] uppercase tracking-wide flex items-center gap-2">
          <svg class="w-6 h-6 text-yellow-500" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z"></path></svg>
          {{ $t('admin.panelTitle') }}
        </h2>
        <p class="text-sm text-gray-600 mt-1">{{ $t('admin.panelSubtitle') }}</p>
      </div>
      <div class="flex items-center gap-2">
        <span class="px-3 py-1 bg-blue-100 text-[#003366] text-xs font-bold uppercase rounded-full border border-blue-200">
          {{ $t('admin.yourLevel', { role: userRoleLabel }) }}
        </span>
      </div>
    </div>

    <NuxtLink v-if="isAdmin" to="/admin/questionarios" class="inline-block bg-[#003366] text-white px-4 py-2 rounded font-medium">{{ $t('admin.manageSurveys') }}</NuxtLink>

    <!-- Navegação por Abas -->
    <div class="border-b border-gray-200">
      <nav class="-mb-px flex flex-wrap gap-x-4 sm:gap-x-8">
        <button
          @click="activeTab = 'users'"
          :class="[
            activeTab === 'users'
              ? 'border-[#003366] text-[#003366] font-bold'
              : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300 font-medium',
            'whitespace-nowrap py-3 px-1 border-b-2 text-sm uppercase tracking-wider flex items-center gap-2'
          ]"
        >
          <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4.354a4 4 0 110 5.292M15 21H3v-1a6 6 0 0112 0v1zm0 0h6v-1a6 6 0 00-9-5.197M13 7a4 4 0 11-8 0 4 4 0 018 0z"></path></svg>
          {{ $t('admin.tabUsers', { n: users.length }) }}
        </button>
        <button
          @click="activeTab = 'reports'"
          :class="[
            activeTab === 'reports'
              ? 'border-[#003366] text-[#003366] font-bold'
              : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300 font-medium',
            'whitespace-nowrap py-3 px-1 border-b-2 text-sm uppercase tracking-wider flex items-center gap-2'
          ]"
        >
          <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z"></path></svg>
          {{ $t('admin.tabReports', { n: reports.length }) }}
        </button>
      </nav>
    </div>

    <!-- Conteúdo da Aba 1: Usuários -->
    <div v-if="activeTab === 'users'" class="space-y-4">
      <!-- Filtros de Usuários -->
      <div class="flex flex-col sm:flex-row justify-between gap-4 bg-white p-4 rounded shadow-sm border border-gray-200">
        <div class="relative flex-1">
          <input
            v-model="userSearch"
            type="text"
            :placeholder="$t('admin.userSearch')"
            class="w-full pl-9 pr-4 py-2 text-sm border border-gray-300 rounded text-gray-900 bg-white placeholder-gray-400 focus:ring-1 focus:ring-[#003366] focus:border-[#003366]"
          />
          <svg class="w-4 h-4 text-gray-400 absolute left-3 top-3" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z"></path></svg>
        </div>
        <div class="flex flex-col sm:flex-row gap-2 min-w-0">
          <select v-model="userRoleFilter" class="w-full sm:w-auto min-w-0 text-sm border border-gray-300 rounded px-3 py-2 bg-white text-gray-900">
            <option value="all" class="text-gray-900 bg-white">{{ $t('admin.allRoles') }}</option>
            <option :value="3" class="text-gray-900 bg-white">{{ $t('admin.roleAdmin') }}</option>
            <option :value="2" class="text-gray-900 bg-white">{{ $t('admin.roleCm') }}</option>
            <option :value="1" class="text-gray-900 bg-white">{{ $t('admin.roleUser') }}</option>
          </select>
          <select v-model="userStatusFilter" class="w-full sm:w-auto min-w-0 text-sm border border-gray-300 rounded px-3 py-2 bg-white text-gray-900">
            <option value="all" class="text-gray-900 bg-white">{{ $t('admin.allStatus') }}</option>
            <option value="active" class="text-gray-900 bg-white">{{ $t('admin.active') }}</option>
            <option value="blocked" class="text-gray-900 bg-white">{{ $t('admin.blocked') }}</option>
          </select>
        </div>
      </div>

      <!-- Tabela de Usuários -->
      <div v-if="pendingUsers" class="flex justify-center py-12">
        <div class="animate-spin h-8 w-8 border-4 border-[#003366] border-t-transparent rounded-full"></div>
      </div>
      <div v-else-if="filteredUsers.length === 0" class="bg-white p-8 text-center rounded border border-gray-200 text-gray-500">
        {{ $t('admin.noUsers') }}
      </div>
      <div v-else class="bg-white rounded shadow-sm border border-gray-200 overflow-x-auto">
        <table class="w-full text-left text-sm text-gray-600 min-w-[700px]">
          <thead class="bg-gray-100 text-gray-800 uppercase text-xs border-b border-gray-200">
            <tr>
              <th class="px-6 py-3">{{ $t('admin.colUser') }}</th>
              <th class="px-6 py-3">{{ $t('admin.colRole') }}</th>
              <th class="px-6 py-3 text-center">{{ $t('admin.colStatus') }}</th>
              <th class="px-6 py-3">{{ $t('admin.colReason') }}</th>
              <th class="px-6 py-3 text-center">{{ $t('admin.colActions') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="u in filteredUsers" :key="u.id" class="border-b border-gray-100 hover:bg-gray-50">
              <td class="px-6 py-4">
                <div class="font-bold text-gray-900">{{ u.name || $t('admin.noName') }}</div>
                <div class="text-xs text-gray-500">{{ u.email }}</div>
              </td>
              <td class="px-6 py-4">
                <span
                  :class="[
                    u.role === 3 ? 'bg-red-100 text-red-800 border-red-200' :
                    u.role === 2 ? 'bg-blue-100 text-blue-800 border-blue-200' :
                    'bg-gray-100 text-gray-800 border-gray-200',
                    'px-2.5 py-1 text-xs font-bold rounded-full border uppercase inline-block'
                  ]"
                >
                  {{ getRoleTitle(u.role) }}
                </span>
              </td>
              <td class="px-6 py-4 text-center">
                <span v-if="!u.isBlocked" class="px-2.5 py-1 bg-green-100 text-green-800 border border-green-200 rounded-full text-xs font-bold uppercase">
                  {{ $t('admin.statusActive') }}
                </span>
                <span v-else class="px-2.5 py-1 bg-red-100 text-red-800 border border-red-200 rounded-full text-xs font-bold uppercase">
                  {{ u.hidePdfsWhenBlocked ? $t('admin.blockedHidden') : $t('admin.blockedKept') }}
                </span>
              </td>
              <td class="px-6 py-4 text-xs max-w-xs truncate text-gray-500">
                {{ u.blockReason || '-' }}
              </td>
              <td class="px-6 py-4 text-center space-x-2 whitespace-nowrap">
                <button
                  v-if="isAdmin"
                  @click="openRoleModal(u)"
                  class="text-blue-600 hover:text-blue-800 text-xs font-bold uppercase underline"
                >
                  {{ $t('admin.changeRole') }}
                </button>
                <button
                  @click="openBlockUserModal(u)"
                  class="text-[#003366] hover:text-red-700 text-xs font-bold uppercase bg-gray-100 hover:bg-gray-200 px-3 py-1.5 rounded border border-gray-300"
                >
                  {{ $t('admin.manageBlock') }}
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Conteúdo da Aba 2: Boletins / PDFs -->
    <div v-if="activeTab === 'reports'" class="space-y-4">
      <!-- Filtros de Boletins -->
      <div class="flex flex-col sm:flex-row justify-between gap-4 bg-white p-4 rounded shadow-sm border border-gray-200">
        <div class="relative flex-1">
          <input
            v-model="reportSearch"
            type="text"
            :placeholder="$t('admin.reportSearch')"
            class="w-full pl-9 pr-4 py-2 text-sm border border-gray-300 rounded text-gray-900 bg-white placeholder-gray-400 focus:ring-1 focus:ring-[#003366] focus:border-[#003366]"
          />
          <svg class="w-4 h-4 text-gray-400 absolute left-3 top-3" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z"></path></svg>
        </div>
        <div class="flex flex-col sm:flex-row gap-2 min-w-0">
          <select v-model="reportStatusFilter" class="w-full sm:w-auto min-w-0 text-sm border border-gray-300 rounded px-3 py-2 bg-white text-gray-900">
            <option value="all" class="text-gray-900 bg-white">{{ $t('admin.allReports') }}</option>
            <option value="active" class="text-gray-900 bg-white">{{ $t('admin.reportsActive') }}</option>
            <option value="blocked" class="text-gray-900 bg-white">{{ $t('admin.reportsBlocked') }}</option>
          </select>
        </div>
      </div>

      <!-- Tabela de Boletins -->
      <div v-if="pendingReports" class="flex justify-center py-12">
        <div class="animate-spin h-8 w-8 border-4 border-[#003366] border-t-transparent rounded-full"></div>
      </div>
      <div v-else-if="filteredReports.length === 0" class="bg-white p-8 text-center rounded border border-gray-200 text-gray-500">
        {{ $t('admin.noReports') }}
      </div>
      <div v-else class="bg-white rounded shadow-sm border border-gray-200 overflow-x-auto">
        <table class="w-full text-left text-sm text-gray-600 min-w-[700px]">
          <thead class="bg-gray-100 text-gray-800 uppercase text-xs border-b border-gray-200">
            <tr>
              <th class="px-6 py-3">{{ $t('admin.colTitle') }}</th>
              <th class="px-6 py-3">{{ $t('admin.colAuthor') }}</th>
              <th class="px-6 py-3 text-center">{{ $t('admin.colPublic') }}</th>
              <th class="px-6 py-3 text-center">{{ $t('admin.colModeration') }}</th>
              <th class="px-6 py-3">{{ $t('admin.colDate') }}</th>
              <th class="px-6 py-3 text-center">{{ $t('admin.colActions') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="r in filteredReports" :key="r.id" class="border-b border-gray-100 hover:bg-gray-50">
              <td class="px-6 py-4 font-bold text-gray-900 max-w-xs truncate">
                {{ r.title || $t('admin.noTitle') }}
              </td>
              <td class="px-6 py-4 text-xs">
                <div class="font-bold text-gray-800">{{ r.createdBy?.name || $t('admin.unknownAuthor') }}</div>
                <div class="text-gray-500">{{ r.createdBy?.email }}</div>
              </td>
              <td class="px-6 py-4 text-center">
                <span v-if="r.isPublic" class="px-2 py-1 bg-green-100 text-green-800 rounded text-xs font-bold">{{ $t('common.yes') }}</span>
                <span v-else class="px-2 py-1 bg-gray-100 text-gray-800 rounded text-xs font-bold">{{ $t('common.no') }}</span>
              </td>
              <td class="px-6 py-4 text-center">
                <span v-if="!r.isBlocked" class="px-2.5 py-1 bg-green-100 text-green-800 border border-green-200 rounded-full text-xs font-bold uppercase">
                  {{ $t('admin.released') }}
                </span>
                <span v-else class="px-2.5 py-1 bg-red-100 text-red-800 border border-red-200 rounded-full text-xs font-bold uppercase" :title="r.blockReason">
                  {{ $t('admin.statusBlocked') }}
                </span>
              </td>
              <td class="px-6 py-4 text-xs whitespace-nowrap">
                {{ formatDate(r.createdAt) }}
              </td>
              <td class="px-6 py-4 text-center space-x-2 whitespace-nowrap">
                <button
                  @click="router.push(`/report/${r.id}`)"
                  class="text-blue-600 hover:text-blue-800 text-xs font-bold uppercase underline"
                >
                  {{ $t('admin.view') }}
                </button>
                <button
                  @click="openBlockReportModal(r)"
                  :class="[
                    r.isBlocked ? 'bg-green-100 text-green-800 border-green-300 hover:bg-green-200' : 'bg-red-50 text-red-700 border-red-200 hover:bg-red-100',
                    'text-xs font-bold uppercase px-3 py-1.5 rounded border'
                  ]"
                >
                  {{ r.isBlocked ? $t('admin.unblockPdf') : $t('admin.blockPdf') }}
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- MODAL 1: Alterar Cargo de Usuário (Admin Apenas) -->
    <div v-if="selectedUserForRole" class="fixed inset-0 z-50 bg-black/50 flex items-center justify-center p-4">
      <div class="bg-white rounded-lg shadow-xl w-full max-w-md p-6 space-y-4">
        <h3 class="text-lg font-bold text-[#003366] uppercase">{{ $t('admin.roleModalTitle') }}</h3>
        <p class="text-sm text-gray-600">
          <i18n-t keypath="admin.roleModalText" scope="global"><template #name><strong class="text-gray-900">{{ selectedUserForRole.name }}</strong></template><template #email>{{ selectedUserForRole.email }}</template></i18n-t>
        </p>

        <div class="space-y-2">
          <label class="block text-xs font-bold uppercase text-gray-700">{{ $t('admin.selectRole') }}</label>
          <select v-model="newRoleValue" class="w-full border border-gray-300 rounded p-2.5 text-sm bg-white text-gray-900 font-medium">
            <option :value="1" class="text-gray-900 bg-white">{{ $t('admin.roleUserLong') }}</option>
            <option :value="2" class="text-gray-900 bg-white">{{ $t('admin.roleCmLong') }}</option>
            <option :value="3" class="text-gray-900 bg-white">{{ $t('admin.roleAdminLong') }}</option>
          </select>
        </div>

        <div class="flex justify-end gap-3 pt-4 border-t border-gray-100">
          <button @click="selectedUserForRole = null" class="px-4 py-2 text-sm text-gray-600 hover:text-gray-800 font-bold uppercase">
            {{ $t('common.cancel') }}
          </button>
          <button @click="saveUserRole" class="px-4 py-2 bg-[#003366] text-white text-sm font-bold rounded uppercase hover:bg-[#002244]">
            {{ $t('admin.saveRole') }}
          </button>
        </div>
      </div>
    </div>

    <!-- MODAL 2: Gerenciar Bloqueio de Usuário -->
    <div v-if="selectedUserForBlock" class="fixed inset-0 z-50 bg-black/50 flex items-center justify-center p-4">
      <div class="bg-white rounded-lg shadow-xl w-full max-w-lg p-6 space-y-4">
        <h3 class="text-lg font-bold text-[#003366] uppercase flex items-center gap-2">
          <svg class="w-5 h-5 text-red-600" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z"></path></svg>
          {{ $t('admin.blockModalTitle') }}
        </h3>
        <p class="text-sm text-gray-600">
          {{ $t('admin.userLabel') }} <strong class="text-gray-900">{{ selectedUserForBlock.name }}</strong> ({{ selectedUserForBlock.email }}).
        </p>

        <!-- Opções de Bloqueio -->
        <div class="space-y-3">
          <label class="block text-xs font-bold uppercase text-gray-700">{{ $t('admin.selectAction') }}</label>
          
          <label class="flex items-start gap-3 p-3 border rounded-lg cursor-pointer hover:bg-gray-50 transition-colors" :class="blockOptionChoice === 'block_and_hide' ? 'border-red-500 bg-red-50/50' : 'border-gray-200'">
            <input type="radio" v-model="blockOptionChoice" value="block_and_hide" class="mt-1" />
            <div>
              <div class="font-bold text-sm text-red-900">🚫 {{ $t('admin.optHide') }}</div>
              <div class="text-xs text-gray-600">{{ $t('admin.optHideDesc') }}</div>
            </div>
          </label>

          <label class="flex items-start gap-3 p-3 border rounded-lg cursor-pointer hover:bg-gray-50 transition-colors" :class="blockOptionChoice === 'block_keep_pdfs' ? 'border-amber-500 bg-amber-50/50' : 'border-gray-200'">
            <input type="radio" v-model="blockOptionChoice" value="block_keep_pdfs" class="mt-1" />
            <div>
              <div class="font-bold text-sm text-amber-900">⏸️ {{ $t('admin.optKeep') }}</div>
              <div class="text-xs text-gray-600">{{ $t('admin.optKeepDesc') }}</div>
            </div>
          </label>

          <label class="flex items-start gap-3 p-3 border rounded-lg cursor-pointer hover:bg-gray-50 transition-colors" :class="blockOptionChoice === 'unblock' ? 'border-green-500 bg-green-50/50' : 'border-gray-200'">
            <input type="radio" v-model="blockOptionChoice" value="unblock" class="mt-1" />
            <div>
              <div class="font-bold text-sm text-green-900">🟢 {{ $t('admin.optUnblock') }}</div>
              <div class="text-xs text-gray-600">{{ $t('admin.optUnblockDesc') }}</div>
            </div>
          </label>
        </div>

        <!-- Campo Motivo -->
        <div v-if="blockOptionChoice !== 'unblock'" class="space-y-1">
          <label class="block text-xs font-bold uppercase text-gray-700">{{ $t('admin.reasonOptional') }}</label>
          <textarea
            v-model="userBlockReason"
            rows="2"
            :placeholder="$t('admin.reasonPlaceholder')"
            class="w-full text-sm border border-gray-300 rounded p-2 text-gray-900 bg-white placeholder-gray-400 focus:ring-1 focus:ring-[#003366]"
          ></textarea>
        </div>

        <div class="flex justify-end gap-3 pt-4 border-t border-gray-100">
          <button @click="selectedUserForBlock = null" class="px-4 py-2 text-sm text-gray-600 hover:text-gray-800 font-bold uppercase">
            {{ $t('common.cancel') }}
          </button>
          <button @click="saveUserBlock" class="px-4 py-2 bg-red-700 text-white text-sm font-bold rounded uppercase hover:bg-red-800">
            {{ $t('admin.confirmAction') }}
          </button>
        </div>
      </div>
    </div>

    <!-- MODAL 3: Bloqueio Individual de Boletim / PDF -->
    <div v-if="selectedReportForBlock" class="fixed inset-0 z-50 bg-black/50 flex items-center justify-center p-4">
      <div class="bg-white rounded-lg shadow-xl w-full max-w-md p-6 space-y-4">
        <h3 class="text-lg font-bold text-[#003366] uppercase">
          {{ selectedReportForBlock.isBlocked ? $t('admin.unblockReportTitle') : $t('admin.blockReportTitle') }}
        </h3>
        <p class="text-sm text-gray-600">
          {{ $t('admin.reportLabel') }} <strong class="text-gray-900">{{ selectedReportForBlock.title || $t('admin.noTitle') }}</strong>
        </p>

        <div v-if="!selectedReportForBlock.isBlocked" class="space-y-2">
          <label class="block text-xs font-bold uppercase text-gray-700">{{ $t('admin.reason') }}</label>
          <textarea
            v-model="reportBlockReason"
            rows="3"
            :placeholder="$t('admin.reportReasonPlaceholder')"
            class="w-full text-sm border border-gray-300 rounded p-2 text-gray-900 bg-white placeholder-gray-400 focus:ring-1 focus:ring-[#003366]"
          ></textarea>
        </div>
        <div v-else class="text-sm text-gray-700 bg-gray-50 p-3 rounded border border-gray-200">
          {{ $t('admin.currentlyBlocked') }}
        </div>

        <div class="flex justify-end gap-3 pt-4 border-t border-gray-100">
          <button @click="selectedReportForBlock = null" class="px-4 py-2 text-sm text-gray-600 hover:text-gray-800 font-bold uppercase">
            {{ $t('common.cancel') }}
          </button>
          <button
            @click="saveReportBlock"
            :class="[
              selectedReportForBlock.isBlocked ? 'bg-green-700 hover:bg-green-800' : 'bg-red-700 hover:bg-red-800',
              'px-4 py-2 text-white text-sm font-bold rounded uppercase'
            ]"
          >
            {{ selectedReportForBlock.isBlocked ? $t('admin.unblock') : $t('admin.blockPdf') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'

definePageMeta({
  middleware: [
    function () {
      const { canModerate, isAuthenticated } = useAuth()
      if (!isAuthenticated.value || !canModerate.value) {
        return navigateTo('/dashboard')
      }
    }
  ]
})

const { user, token, isAdmin } = useAuth()
const router = useRouter()
const { t, locale } = useI18n()

const config = useRuntimeConfig()
const apiBase = config.public.apiBaseUrl

const activeTab = ref('users')

// Dados e Filtros de Usuários
const users = ref([])
const pendingUsers = ref(true)
const userSearch = ref('')
const userRoleFilter = ref('all')
const userStatusFilter = ref('all')

// Dados e Filtros de Boletins
const reports = ref([])
const pendingReports = ref(true)
const reportSearch = ref('')
const reportStatusFilter = ref('all')

// Modais
const selectedUserForRole = ref(null)
const newRoleValue = ref(1)

const selectedUserForBlock = ref(null)
const blockOptionChoice = ref('block_and_hide')
const userBlockReason = ref('')

const selectedReportForBlock = ref(null)
const reportBlockReason = ref('')

const userRoleLabel = computed(() => {
  if (user.value?.role === 3) return t('admin.roleAdmin')
  if (user.value?.role === 2) return t('admin.roleCm')
  return t('admin.roleUser')
})

const getRoleTitle = (role) => {
  if (role === 3) return t('admin.roleAdminShort')
  if (role === 2) return t('admin.roleCm')
  return t('admin.roleUserShort')
}

const formatDate = (dateString) => {
  if (!dateString) return ''
  const date = new Date(dateString)
  return new Intl.DateTimeFormat(locale.value, {
    timeZone: 'America/Sao_Paulo',
    day: '2-digit', month: '2-digit', year: 'numeric',
    hour: '2-digit', minute: '2-digit'
  }).format(date)
}

// Fetch Usuários
const fetchUsers = async () => {
  pendingUsers.value = true
  try {
    const data = await $fetch(`${apiBase}/admin/users`, {
      headers: { Authorization: `Bearer ${token.value}` }
    })
    users.value = data
  } catch (err) {
    alert(t('admin.errUsers', { error: err.message }))
  } finally {
    pendingUsers.value = false
  }
}

// Fetch Boletins
const fetchReports = async () => {
  pendingReports.value = true
  try {
    const data = await $fetch(`${apiBase}/admin/reports`, {
      headers: { Authorization: `Bearer ${token.value}` }
    })
    reports.value = data
  } catch (err) {
    alert(t('admin.errReports', { error: err.message }))
  } finally {
    pendingReports.value = false
  }
}

onMounted(() => {
  fetchUsers()
  fetchReports()
})

// Computados de Filtragem
const filteredUsers = computed(() => {
  return users.value.filter(u => {
    const matchesSearch =
      u.name?.toLowerCase().includes(userSearch.value.toLowerCase()) ||
      u.email?.toLowerCase().includes(userSearch.value.toLowerCase())

    const matchesRole = userRoleFilter.value === 'all' || u.role === Number(userRoleFilter.value)

    const matchesStatus =
      userStatusFilter.value === 'all' ||
      (userStatusFilter.value === 'blocked' && u.isBlocked) ||
      (userStatusFilter.value === 'active' && !u.isBlocked)

    return matchesSearch && matchesRole && matchesStatus
  })
})

const filteredReports = computed(() => {
  return reports.value.filter(r => {
    const matchesSearch =
      r.title?.toLowerCase().includes(reportSearch.value.toLowerCase()) ||
      r.createdBy?.name?.toLowerCase().includes(reportSearch.value.toLowerCase()) ||
      r.createdBy?.email?.toLowerCase().includes(reportSearch.value.toLowerCase())

    const matchesStatus =
      reportStatusFilter.value === 'all' ||
      (reportStatusFilter.value === 'blocked' && r.isBlocked) ||
      (reportStatusFilter.value === 'active' && !r.isBlocked)

    return matchesSearch && matchesStatus
  })
})

// Ações de Alteração de Cargo
const openRoleModal = (u) => {
  selectedUserForRole.value = u
  newRoleValue.value = u.role || 1
}

const saveUserRole = async () => {
  if (!selectedUserForRole.value) return
  try {
    await $fetch(`${apiBase}/admin/users/${selectedUserForRole.value.id}/role`, {
      method: 'PATCH',
      headers: { Authorization: `Bearer ${token.value}` },
      body: { role: Number(newRoleValue.value) }
    })
    selectedUserForRole.value = null
    fetchUsers()
  } catch (err) {
    alert(t('admin.errRole', { error: err.message }))
  }
}

// Ações de Bloqueio de Usuário
const openBlockUserModal = (u) => {
  selectedUserForBlock.value = u
  userBlockReason.value = u.blockReason || ''

  if (!u.isBlocked) {
    blockOptionChoice.value = 'block_and_hide'
  } else if (u.hidePdfsWhenBlocked) {
    blockOptionChoice.value = 'block_and_hide'
  } else {
    blockOptionChoice.value = 'block_keep_pdfs'
  }
}

const saveUserBlock = async () => {
  if (!selectedUserForBlock.value) return

  let isBlocked = true
  let hidePdfs = false

  if (blockOptionChoice.value === 'unblock') {
    isBlocked = false
    hidePdfs = false
  } else if (blockOptionChoice.value === 'block_and_hide') {
    isBlocked = true
    hidePdfs = true
  } else if (blockOptionChoice.value === 'block_keep_pdfs') {
    isBlocked = true
    hidePdfs = false
  }

  try {
    await $fetch(`${apiBase}/admin/users/${selectedUserForBlock.value.id}/block`, {
      method: 'PATCH',
      headers: { Authorization: `Bearer ${token.value}` },
      body: {
        isBlocked,
        hidePdfs,
        reason: isBlocked ? userBlockReason.value : ''
      }
    })
    selectedUserForBlock.value = null
    fetchUsers()
    fetchReports()
  } catch (err) {
    alert(t('admin.errUserBlock', { error: err.message }))
  }
}

// Ações de Bloqueio de PDF / Boletim
const openBlockReportModal = (r) => {
  selectedReportForBlock.value = r
  reportBlockReason.value = r.blockReason || ''
}

const saveReportBlock = async () => {
  if (!selectedReportForBlock.value) return
  const willBlock = !selectedReportForBlock.value.isBlocked

  try {
    await $fetch(`${apiBase}/admin/reports/${selectedReportForBlock.value.id}/block`, {
      method: 'PATCH',
      headers: { Authorization: `Bearer ${token.value}` },
      body: {
        isBlocked: willBlock,
        reason: willBlock ? reportBlockReason.value : ''
      }
    })
    selectedReportForBlock.value = null
    fetchReports()
  } catch (err) {
    alert(t('admin.errReportBlock', { error: err.message }))
  }
}
</script>
