// Acessos da equipe na administração. Só esconde o que não vale para a pessoa: o backend confere em toda rota.
export const ABILITIES = ['owner', 'admin', 'moderation', 'content', 'auditor']
const CODES = ['forbidden', 'admin_self', 'not_found', 'invalid_request', 'change_conflict', 'change_already_undone', 'change_not_undoable']

export const useStaff = () => {
  const { token, user, can, fetchUser } = useAuth()
  const { t } = useI18n()
  const apiBase = useRuntimeConfig().public.apiBaseUrl
  const api = (path, options = {}) => $fetch(`${apiBase}/admin${path}`, { ...options, headers: { Authorization: `Bearer ${token.value}` } })
  const codeText = code => t(`staff.errors.${CODES.includes(code) ? code : 'unknown'}`)
  const errorOf = e => codeText(e?.data?.error)
  const abilityNames = list => (list || []).map(a => ABILITIES.includes(a) ? t(`staff.abilities.${a}.name`) : a).join(', ')
  const isOwner = computed(() => !!user.value?.abilities?.includes('owner'))
  return { api, user, can, fetchUser, codeText, errorOf, abilityNames, isOwner }
}
