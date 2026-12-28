<script setup>
import { ref, reactive, computed, onMounted, onUnmounted, watch } from 'vue'

const tabs = [
  { key: 'overview', label: '概览', icon: '▦' },
  { key: 'bank', label: '题库', icon: '☰' },
  { key: 'practice', label: '练习', icon: '✎' },
  { key: 'exam', label: '考试', icon: '⏱' },
  { key: 'record', label: '记录', icon: '✓' },
]
const activeTab = ref('overview')
const toast = reactive({ show: false, text: '', type: 'success' })
let toastTimer = null
function notify(text, type = 'success') {
  toast.text = text
  toast.type = type
  toast.show = true
  clearTimeout(toastTimer)
  toastTimer = setTimeout(() => (toast.show = false), 3000)
}

async function api(path, options = {}) {
  const res = await fetch('/api/v1' + path, {
    headers: { 'Content-Type': 'application/json' },
    ...options,
  })
  let body
  try { body = await res.json() } catch { throw new Error('服务返回格式异常') }
  if (!res.ok || body.code !== 0) {
    const err = new Error(body.message || '请求失败')
    err.data = body
    throw err
  }
  return body.data
}

const typeOptions = [
  { value: 'single', label: '单选题' },
  { value: 'multiple', label: '多选题' },
  { value: 'judge', label: '判断题' },
  { value: 'blank', label: '填空题' },
]
const diffOptions = [
  { value: 'easy', label: '简单' },
  { value: 'medium', label: '中等' },
  { value: 'hard', label: '困难' },
]
const labelOf = (list, value) => list.find((x) => x.value === value)?.label || value
const blankCount = (stem) => Math.max(1, (stem.match(/_+/g) || []).length)
const letters = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ'

function formatAnswer(q, arr = []) {
  if (!arr?.length) return '未作答'
  if (q.type === 'single' || q.type === 'multiple') {
    return arr.map((a) => `${a}. ${q.options?.[a.charCodeAt(0) - 65] || ''}`).join('，')
  }
  if (q.type === 'judge') return arr[0]
  return arr.join(' / ')
}
function fmtTime(sec) {
  sec = Math.max(0, sec | 0)
  return `${String(Math.floor(sec / 60)).padStart(2, '0')}:${String(sec % 60).padStart(2, '0')}`
}

/* ---------------- 元数据 ---------------- */
const categories = ref([])
async function loadMeta() {
  try {
    const m = await api('/questions/meta')
    categories.value = m.categories || []
  } catch (e) { notify(e.message, 'error') }
}

/* ---------------- 概览 ---------------- */
const overview = ref({ question_count: 0, exam_count: 0, wrong_count: 0, accuracy: 0, avg_score: 0 })
const categoryStats = ref([])
async function loadOverview() {
  try {
    const [o, s] = await Promise.all([api('/stats/overview'), api('/stats/category')])
    overview.value = o
    categoryStats.value = s.items || []
  } catch (e) { notify(e.message, 'error') }
}

/* ---------------- 题库 ---------------- */
// 搜索词与筛选条件分离：搜索做防抖，下拉筛选立即生效，避免大题库下每敲一个字都请求。
const qFilters = reactive({ type: '', difficulty: '', category: '' })
const keywordInput = ref('')
const qList = ref([])
const qTotal = ref(0)
const qPage = ref(1)
const qPageSize = ref(20)
const qLoading = ref(false)
const jumpPage = ref(1)
// 窄屏默认收起筛选，避免四个控件占满首屏；桌面端始终展开。
const filterOpen = ref(false)
const activeFilterCount = computed(() =>
  [qFilters.type, qFilters.difficulty, qFilters.category].filter(Boolean).length + (keywordInput.value.trim() ? 1 : 0),
)
const qPages = computed(() => Math.max(1, Math.ceil(qTotal.value / qPageSize.value)))
let searchTimer = null

async function loadQuestions() {
  qLoading.value = true
  try {
    const params = new URLSearchParams({ page: qPage.value, page_size: qPageSize.value })
    if (keywordInput.value.trim()) params.set('keyword', keywordInput.value.trim())
    Object.entries(qFilters).forEach(([k, v]) => { if (v) params.set(k, v) })
    const data = await api('/questions?' + params)
    qList.value = data.items || []
    qTotal.value = data.total || 0
    jumpPage.value = qPage.value
  } catch (e) { notify(e.message, 'error') }
  finally { qLoading.value = false }
}
function resetAndLoad() { qPage.value = 1; loadQuestions() }
watch(keywordInput, () => {
  clearTimeout(searchTimer)
  searchTimer = setTimeout(resetAndLoad, 350)
})
watch(() => ({ ...qFilters }), resetAndLoad)
function goPage(step) {
  const target = Math.min(qPages.value, Math.max(1, qPage.value + step))
  if (target === qPage.value) return
  qPage.value = target
  loadQuestions()
}
function jumpToPage() {
  const target = Math.min(qPages.value, Math.max(1, Number(jumpPage.value) || 1))
  jumpPage.value = target
  if (target === qPage.value) return
  qPage.value = target
  loadQuestions()
}

const qModal = ref(false)
const qForm = reactive({
  id: 0, type: 'single', stem: '', options: ['', '', '', ''],
  answer: '', analysis: '', difficulty: 'easy', category: '',
})
function openCreate() {
  Object.assign(qForm, { id: 0, type: 'single', stem: '', options: ['', '', '', ''], answer: '', analysis: '', difficulty: 'easy', category: '' })
  qModal.value = true
}
function openEdit(q) {
  Object.assign(qForm, {
    id: q.id, type: q.type, stem: q.stem,
    options: [0, 1, 2, 3].map((i) => q.options?.[i] || ''),
    answer: (q.answer || []).join(q.type === 'blank' ? '|' : ','),
    analysis: q.analysis || '', difficulty: q.difficulty, category: q.category,
  })
  qModal.value = true
}
async function saveQuestion() {
  try {
    const payload = {
      type: qForm.type, stem: qForm.stem,
      options: qForm.type === 'single' || qForm.type === 'multiple' ? qForm.options.filter(Boolean) : [],
      answer: qForm.answer.split(qForm.type === 'blank' ? '|' : /[,，、]/).map((s) => s.trim()).filter(Boolean),
      analysis: qForm.analysis, difficulty: qForm.difficulty, category: qForm.category,
    }
    await api(qForm.id ? '/questions/' + qForm.id : '/questions', {
      method: qForm.id ? 'PUT' : 'POST', body: JSON.stringify(payload),
    })
    qModal.value = false
    notify('题目已保存')
    await Promise.all([loadQuestions(), loadMeta()])
  } catch (e) { notify(e.message, 'error') }
}
async function deleteQuestion(q) {
  if (!confirm(`确定删除题目「${q.stem.slice(0, 24)}…」吗？`)) return
  try {
    await api('/questions/' + q.id, { method: 'DELETE' })
    notify('已删除')
    await Promise.all([loadQuestions(), loadMeta()])
  } catch (e) { notify(e.message, 'error') }
}
function exportUrl() {
  const params = new URLSearchParams()
  if (keywordInput.value.trim()) params.set('keyword', keywordInput.value.trim())
  Object.entries(qFilters).forEach(([key, value]) => { if (value) params.set(key, value) })
  return '/api/v1/excel/export?' + params.toString()
}
const importErrors = ref([])
async function importExcel(e) {
  const file = e.target.files?.[0]
  if (!file) return
  const fd = new FormData()
  fd.append('file', file)
  importErrors.value = []
  try {
    const res = await fetch('/api/v1/excel/import', { method: 'POST', body: fd })
    const body = await res.json()
    if (!res.ok || body.code !== 0) {
      importErrors.value = body.errors || []
      throw new Error(body.message || '导入失败')
    }
    const added = body.data.imported
    const skipped = body.data.skipped || 0
    if (added === 0) notify(`没有新增题目（${skipped} 条与题库重复，已跳过）`, 'info')
    else notify(skipped ? `导入 ${added} 道题，跳过 ${skipped} 道重复题` : `成功导入 ${added} 道题`)
    await Promise.all([loadQuestions(), loadMeta(), loadOverview()])
  } catch (err) { notify(err.message, 'error') }
  e.target.value = ''
}

/* ---------------- 练习模式 ---------------- */
const pConfig = reactive({ count: 10, type: '', difficulty: '', category: '', wrong_only: false })
const pQuestions = ref([])
const pIndex = ref(0)
const pAnswers = reactive({})
const pFeedback = ref(null)
const pCorrect = ref(0)
const pFinished = ref(false)
const currentPractice = computed(() => (pFinished.value ? null : pQuestions.value[pIndex.value] || null))

async function startPractice() {
  try {
    const params = new URLSearchParams({ count: pConfig.count })
    ;['type', 'difficulty', 'category'].forEach((k) => { if (pConfig[k]) params.set(k, pConfig[k]) })
    if (pConfig.wrong_only) params.set('wrong_only', 'true')
    const data = await api('/practice/questions?' + params)
    pQuestions.value = data.items || []
    if (!pQuestions.value.length) { notify('没有符合条件的题目', 'error'); return }
    pQuestions.value.forEach((q) => { pAnswers[q.id] = q.type === 'blank' ? Array(blankCount(q.stem)).fill('') : [] })
    pIndex.value = 0
    pFeedback.value = null
    pCorrect.value = 0
    pFinished.value = false
  } catch (e) { notify(e.message, 'error') }
}
function choosePractice(q, value) {
  if (pFeedback.value) return
  if (q.type === 'multiple') {
    const cur = pAnswers[q.id] || []
    pAnswers[q.id] = cur.includes(value) ? cur.filter((x) => x !== value) : [...cur, value]
  } else {
    pAnswers[q.id] = [value]
  }
}
function setBlank(index, value) {
  const q = currentPractice.value
  const arr = [...(pAnswers[q.id] || [])]
  arr[index] = value
  pAnswers[q.id] = arr
}
async function checkPractice() {
  const q = currentPractice.value
  try {
    const data = await api('/practice/check', {
      method: 'POST', body: JSON.stringify({ question_id: q.id, answer: pAnswers[q.id] || [] }),
    })
    pFeedback.value = data
    if (data.correct) pCorrect.value++
  } catch (e) { notify(e.message, 'error') }
}
function nextPractice() {
  if (pIndex.value + 1 >= pQuestions.value.length) pFinished.value = true
  else { pIndex.value++; pFeedback.value = null }
}

/* ---------------- 模拟考试 ---------------- */
const eConfig = reactive({ count: 10, duration_min: 30, type: '', difficulty: '', category: '' })
const eSession = ref(null)
const eQuestions = ref([])
const eAnswers = reactive({})
const eRemaining = ref(0)
const eIndex = ref(0)
const eResult = ref(null)
const eSubmitting = ref(false)
let timer = null
const currentExam = computed(() => eQuestions.value[eIndex.value] || null)

async function startExam() {
  try {
    const data = await api('/exams', { method: 'POST', body: JSON.stringify(eConfig) })
    eSession.value = data.session
    eQuestions.value = data.questions || []
    eQuestions.value.forEach((q) => {
      // 只有填空题需要按空位预置答案，其余题型从空数组开始，否则会多出一个空答案。
      eAnswers[q.id] = q.type === 'blank' ? Array(blankCount(q.stem)).fill('') : []
    })
    eRemaining.value = data.remaining_sec
    eIndex.value = 0
    eResult.value = null
    startTimer()
  } catch (e) { notify(e.message, 'error') }
}
function startTimer() {
  clearInterval(timer)
  timer = setInterval(() => {
    if (eRemaining.value > 0) eRemaining.value--
    else { clearInterval(timer); submitExam(true) }
  }, 1000)
}
function chooseExam(q, value) {
  if (q.type === 'multiple') {
    const cur = eAnswers[q.id] || []
    eAnswers[q.id] = cur.includes(value) ? cur.filter((x) => x !== value) : [...cur, value]
  } else {
    eAnswers[q.id] = [value]
  }
  saveExamAnswer(q)
}
function setExamBlank(index, value) {
  const q = currentExam.value
  const arr = [...(eAnswers[q.id] || [])]
  arr[index] = value
  eAnswers[q.id] = arr
  saveExamAnswer(q)
}
async function saveExamAnswer(q) {
  if (!eSession.value || eResult.value) return
  try {
    await api(`/exams/${eSession.value.id}/answer`, {
      method: 'POST', body: JSON.stringify({ question_id: q.id, answer: eAnswers[q.id] || [] }),
    })
  } catch (e) { notify(e.message, 'error') }
}
async function submitExam(auto = false) {
  if (!eSession.value || eSubmitting.value) return
  eSubmitting.value = true
  clearInterval(timer)
  try {
    const data = await api(`/exams/${eSession.value.id}/submit`, { method: 'POST' })
    eResult.value = data.record
    eSession.value = data.session
    notify(auto ? '考试时间到，已自动交卷' : '交卷成功')
    await Promise.all([loadRecords(), loadWrongs(), loadOverview()])
  } catch (e) { notify(e.message, 'error') }
  finally { eSubmitting.value = false }
}
function answeredCount(q) {
  const a = eAnswers[q.id]
  return a ? a.filter((x) => x && x.trim()).length : 0
}

/* ---------------- 成绩与错题 ---------------- */
const records = ref([])
const recordTotal = ref(0)
const recordPage = ref(1)
const wrongs = ref([])
const wrongTotal = ref(0)
const wrongPage = ref(1)
const wrongPageSize = ref(20)
const wrongCategory = ref('')
const wrongMastered = ref('')
const wrongPages = computed(() => Math.max(1, Math.ceil(wrongTotal.value / wrongPageSize.value)))
const recordDetail = ref(null)
async function loadRecords() {
  try {
    const data = await api(`/records?page=${recordPage.value}&page_size=10`)
    records.value = data.items || []
    recordTotal.value = data.total || 0
  } catch (e) { notify(e.message, 'error') }
}
async function loadWrongs() {
  try {
    const params = new URLSearchParams({ page: wrongPage.value, page_size: wrongPageSize.value })
    if (wrongCategory.value) params.set('category', wrongCategory.value)
    if (wrongMastered.value) params.set('mastered', wrongMastered.value)
    const data = await api('/wrong?' + params)
    wrongs.value = data.items || []
    wrongTotal.value = data.total || 0
  } catch (e) { notify(e.message, 'error') }
}
watch([wrongCategory, wrongMastered], () => { wrongPage.value = 1; loadWrongs() })
function goWrongPage(step) {
  const target = Math.min(wrongPages.value, Math.max(1, wrongPage.value + step))
  if (target === wrongPage.value) return
  wrongPage.value = target
  loadWrongs()
}
async function openRecord(id) {
  try { recordDetail.value = await api('/records/' + id) } catch (e) { notify(e.message, 'error') }
}
async function removeWrong(id) {
  try {
    await api('/wrong/' + id, { method: 'DELETE' })
    notify('已移出错题本')
    await Promise.all([loadWrongs(), loadOverview()])
  } catch (e) { notify(e.message, 'error') }
}

watch(activeTab, (tab) => {
  if (tab === 'overview') loadOverview()
  if (tab === 'bank') { loadQuestions(); loadMeta() }
  if (tab === 'record') { loadRecords(); loadWrongs() }
})
onMounted(async () => {
  await loadMeta()
  await loadOverview()
})
onUnmounted(() => { clearInterval(timer); clearTimeout(toastTimer); clearTimeout(searchTimer) })
</script>

<template>
  <div class="app-shell">
    <header class="topbar">
      <div class="brand">
        <span class="brand-mark">E</span>
        <div>
          <h1>单人考试系统</h1>
          <p>练习 · 模拟考试 · 错题本</p>
        </div>
      </div>
      <span class="badge">单文件版</span>
    </header>

    <nav class="tabs" aria-label="主导航">
      <button v-for="t in tabs" :key="t.key" :class="['tab', { active: activeTab === t.key }]"
        @click="activeTab = t.key">
        <span class="tab-icon">{{ t.icon }}</span>{{ t.label }}
      </button>
    </nav>

    <main class="content">
      <!-- 概览 -->
      <section v-if="activeTab === 'overview'" class="page">
        <div class="page-head"><h2>学习概览</h2><p>数据来自练习与模拟考试记录</p></div>
        <div class="stat-grid">
          <div class="stat-card"><span>题库题目</span><strong>{{ overview.question_count }}</strong><em>道</em></div>
          <div class="stat-card"><span>考试次数</span><strong>{{ overview.exam_count }}</strong><em>次</em></div>
          <div class="stat-card"><span>平均正确率</span><strong>{{ overview.accuracy.toFixed(1) }}</strong><em>%</em></div>
          <div class="stat-card"><span>待复习错题</span><strong>{{ overview.wrong_count }}</strong><em>道</em></div>
        </div>
        <div class="card">
          <h3>分类正确率</h3>
          <div v-if="!categoryStats.length" class="empty">还没有作答记录，去练习或参加一次考试吧。</div>
          <div v-for="s in categoryStats" :key="s.category" class="bar-row">
            <div class="bar-label"><span>{{ s.category }}</span><span>{{ s.accuracy }}%（{{ s.correct }}/{{ s.total }}）</span></div>
            <div class="bar-track"><div class="bar-fill" :style="{ width: Math.min(100, s.accuracy) + '%' }"></div></div>
          </div>
        </div>
        <div class="quick-actions">
          <button class="btn primary" @click="activeTab = 'practice'">开始练习</button>
          <button class="btn" @click="activeTab = 'exam'">模拟考试</button>
          <button class="btn" @click="activeTab = 'bank'">管理题库</button>
        </div>
      </section>

      <!-- 题库 -->
      <section v-else-if="activeTab === 'bank'" class="page">
        <div class="page-head"><h2>题库管理</h2><p>支持单选、多选、判断、填空四种题型</p></div>
        <div class="card">
          <div class="filter-bar">
            <input v-model="keywordInput" class="input" placeholder="搜索题干或分类（自动防抖）" />
            <button class="btn small filter-toggle" :class="{ active: filterOpen || activeFilterCount > 0 }" @click="filterOpen = !filterOpen">
              {{ filterOpen ? '收起筛选' : '筛选' }}<span v-if="activeFilterCount" class="filter-badge">{{ activeFilterCount }}</span>
            </button>
          </div>
          <div class="filter-grid collapsible" :class="{ open: filterOpen }">
            <select v-model="qFilters.type" class="input"><option value="">全部题型</option><option v-for="t in typeOptions" :key="t.value" :value="t.value">{{ t.label }}</option></select>
            <select v-model="qFilters.difficulty" class="input"><option value="">全部难度</option><option v-for="d in diffOptions" :key="d.value" :value="d.value">{{ d.label }}</option></select>
            <select v-model="qFilters.category" class="input"><option value="">全部分类</option><option v-for="c in categories" :key="c.value" :value="c.value">{{ c.value }}</option></select>
          </div>
          <div class="toolbar">
            <button class="btn primary" @click="openCreate">＋ 新建题目</button>
            <a class="btn" href="/api/v1/excel/template">下载模板</a>
            <a class="btn" :href="exportUrl()">导出 Excel</a>
            <label class="btn file-btn">导入 Excel<input type="file" accept=".xlsx,.xls" @change="importExcel" /></label>
          </div>
          <div v-if="importErrors.length" class="error-box">
            <strong>导入失败，共 {{ importErrors.length }} 处错误：</strong>
            <div v-for="e in importErrors.slice(0, 20)" :key="e.row">第 {{ e.row }} 行：{{ e.message }}</div>
          </div>
          <div class="list" :class="{ busy: qLoading }">
            <div v-if="qLoading" class="loading-hint">正在加载…</div>
            <div v-for="q in qList" :key="q.id" class="question-row">
              <div class="row-main">
                <div class="row-title"><span class="chip">{{ labelOf(typeOptions, q.type) }}</span><span class="chip ghost">{{ labelOf(diffOptions, q.difficulty) }}</span><span class="chip ghost">{{ q.category }}</span></div>
                <p :title="q.stem">{{ q.stem }}</p>
                <small>答案：{{ formatAnswer(q, q.answer) }}</small>
              </div>
              <div class="row-actions">
                <button class="btn small" @click="openEdit(q)">编辑</button>
                <button class="btn small danger" @click="deleteQuestion(q)">删除</button>
              </div>
            </div>
            <div v-if="!qList.length && !qLoading" class="empty">暂无题目，点击「新建题目」或导入 Excel。</div>
          </div>
          <div class="pager">
            <div class="pager-left">
              <button class="btn small" :disabled="qPage <= 1" @click="goPage(-1)">上一页</button>
              <button class="btn small" :disabled="qPage >= qPages" @click="goPage(1)">下一页</button>
              <span>第 {{ qPage }} / {{ qPages }} 页 · {{ qTotal }} 道题</span>
            </div>
            <div class="pager-right">
              <label>每页
                <select v-model.number="qPageSize" class="input compact" @change="resetAndLoad">
                  <option :value="10">10</option><option :value="20">20</option>
                  <option :value="50">50</option><option :value="100">100</option>
                </select>
              </label>
              <label>跳至 <input v-model.number="jumpPage" class="input compact" type="number" min="1" :max="qPages" @keyup.enter="jumpToPage" /></label>
              <button class="btn small" @click="jumpToPage">跳转</button>
            </div>
          </div>
        </div>
      </section>

      <!-- 练习 -->
      <section v-else-if="activeTab === 'practice'" class="page">
        <div class="page-head"><h2>练习模式</h2><p>答完立即反馈，不计入成绩</p></div>
        <div v-if="!pQuestions.length" class="card">
          <div class="form-grid">
            <label>题目数量<input v-model.number="pConfig.count" class="input" type="number" min="1" max="100" /></label>
            <label>题型<select v-model="pConfig.type" class="input"><option value="">随机</option><option v-for="t in typeOptions" :key="t.value" :value="t.value">{{ t.label }}</option></select></label>
            <label>难度<select v-model="pConfig.difficulty" class="input"><option value="">随机</option><option v-for="d in diffOptions" :key="d.value" :value="d.value">{{ d.label }}</option></select></label>
            <label>分类<select v-model="pConfig.category" class="input"><option value="">全部分类</option><option v-for="c in categories" :key="c.value" :value="c.value">{{ c.value }}</option></select></label>
          </div>
          <label class="check-line"><input v-model="pConfig.wrong_only" type="checkbox" /> 只练习未掌握的错题</label>
          <button class="btn primary wide" @click="startPractice">开始练习</button>
        </div>

        <div v-else-if="currentPractice" class="card quiz-card">
          <div class="quiz-head">
            <div class="quiz-meta">
              <span>第 {{ pIndex + 1 }} / {{ pQuestions.length }} 题</span>
              <span class="chip">{{ labelOf(typeOptions, currentPractice.type) }}</span>
              <span class="chip ghost">{{ currentPractice.category }}</span>
              <span class="score-tag">已答对 {{ pCorrect }}</span>
            </div>
            <div class="quiz-actions">
              <button v-if="!pFeedback" class="btn primary" @click="checkPractice">提交答案</button>
              <button v-else class="btn primary" @click="nextPractice">{{ pIndex + 1 >= pQuestions.length ? '查看本组结果' : '下一题' }}</button>
            </div>
          </div>
          <h3 class="stem">{{ currentPractice.stem }}</h3>
          <div v-if="currentPractice.type === 'blank'" class="blank-inputs">
            <input v-for="i in blankCount(currentPractice.stem)" :key="i" class="input"
              :value="pAnswers[currentPractice.id]?.[i-1] || ''" :disabled="!!pFeedback"
              placeholder="在此填写答案" @input="setBlank(i-1, $event.target.value)" />
          </div>
          <div v-else class="options">
            <button v-for="(opt, i) in currentPractice.options" :key="i" class="option-btn"
              :class="{ selected: (pAnswers[currentPractice.id] || []).includes(currentPractice.type === 'judge' ? opt : letters[i]) }"
              :disabled="!!pFeedback" @click="choosePractice(currentPractice, currentPractice.type === 'judge' ? opt : letters[i])">
              <span class="opt-key">{{ currentPractice.type === 'judge' ? (i === 0 ? '✓' : '✗') : letters[i] }}</span>{{ opt }}
            </button>
          </div>
          <div v-if="pFeedback" class="feedback" :class="pFeedback.correct ? 'right' : 'wrong'">
            <strong>{{ pFeedback.correct ? '回答正确！' : '回答错误' }}</strong>
            <p>正确答案：{{ formatAnswer(currentPractice, pFeedback.correct_answer) }}</p>
            <p v-if="pFeedback.analysis">解析：{{ pFeedback.analysis }}</p>
          </div>
        </div>
        <div v-else-if="pFinished" class="card center">
          <h3>本组练习结果</h3>
          <p class="big-score">{{ pCorrect }} / {{ pQuestions.length }}</p>
          <p>正确率 {{ (pCorrect / pQuestions.length * 100).toFixed(1) }}%（练习不计入成绩）</p>
          <button class="btn primary" @click="pQuestions = []; pFinished = false">再练一组</button>
        </div>
      </section>

      <!-- 考试 -->
      <section v-else-if="activeTab === 'exam'" class="page">
        <div class="page-head"><h2>模拟考试</h2><p>自动组卷 · 计时计分 · 时间到自动交卷</p></div>

        <div v-if="!eSession || eResult" class="card">
          <div class="form-grid" v-if="!eResult">
            <label>题目数量<input v-model.number="eConfig.count" class="input" type="number" min="1" max="100" /></label>
            <label>考试时长（分钟）<input v-model.number="eConfig.duration_min" class="input" type="number" min="1" max="300" /></label>
            <label>题型<select v-model="eConfig.type" class="input"><option value="">随机</option><option v-for="t in typeOptions" :key="t.value" :value="t.value">{{ t.label }}</option></select></label>
            <label>难度<select v-model="eConfig.difficulty" class="input"><option value="">随机</option><option v-for="d in diffOptions" :key="d.value" :value="d.value">{{ d.label }}</option></select></label>
            <label>分类<select v-model="eConfig.category" class="input"><option value="">全部分类</option><option v-for="c in categories" :key="c.value" :value="c.value">{{ c.value }}</option></select></label>
          </div>
          <button v-if="!eResult" class="btn primary wide" @click="startExam">开始考试</button>

          <div v-if="eResult" class="result-box">
            <div class="score-ring"><strong>{{ eResult.score.toFixed(1) }}</strong><span>分</span></div>
            <p>答对 {{ eResult.correct_count }} / {{ eResult.total_count }} 题 · 用时 {{ fmtTime(eResult.duration_sec) }} · {{ eResult.status === 'expired' ? '超时自动交卷' : '正常交卷' }}</p>
            <div class="review-list">
              <div v-for="d in eResult.details" :key="d.id" class="review-item" :class="d.is_correct ? 'right' : 'wrong'">
                <div class="row-title"><span class="chip" :class="d.is_correct ? 'ok' : 'bad'">{{ d.is_correct ? '正确' : '错误' }}</span><span class="chip ghost">{{ d.category }}</span></div>
                <p>{{ d.stem }}</p>
                <small>你的答案：{{ formatAnswer(d, d.user_answer) }}</small>
                <small>正确答案：{{ formatAnswer(d, d.correct_answer) }}</small>
                <small v-if="d.analysis">解析：{{ d.analysis }}</small>
              </div>
            </div>
            <button class="btn primary" @click="eResult = null; eSession = null">再考一次</button>
          </div>
        </div>

        <div v-else-if="currentExam" class="card quiz-card">
          <div class="exam-bar">
            <div class="timer" :class="{ urgent: eRemaining < 60 }">⏱ {{ fmtTime(eRemaining) }}</div>
            <span class="exam-pos">第 {{ eIndex + 1 }} / {{ eQuestions.length }} 题</span>
            <div class="quiz-actions">
              <button class="btn" :disabled="eIndex === 0" @click="eIndex--">上一题</button>
              <button class="btn" :disabled="eIndex >= eQuestions.length - 1" @click="eIndex++">下一题</button>
              <button class="btn primary" @click="submitExam(false)">交卷</button>
            </div>
          </div>
          <div class="nav-grid">
            <button v-for="(q, i) in eQuestions" :key="q.id" class="nav-btn"
              :class="{ current: i === eIndex, done: answeredCount(q) > 0 }" @click="eIndex = i">{{ i + 1 }}</button>
          </div>
          <div class="quiz-head">
            <div class="quiz-meta">
              <span class="chip">{{ labelOf(typeOptions, currentExam.type) }}</span>
              <span class="chip ghost">{{ currentExam.category }}</span>
            </div>
          </div>
          <h3 class="stem">{{ currentExam.stem }}</h3>
          <div v-if="currentExam.type === 'blank'" class="blank-inputs">
            <input v-for="i in blankCount(currentExam.stem)" :key="i" class="input"
              :value="eAnswers[currentExam.id]?.[i-1] || ''" placeholder="在此填写答案"
              @input="setExamBlank(i-1, $event.target.value)" @blur="saveExamAnswer(currentExam)" />
          </div>
          <div v-else class="options">
            <button v-for="(opt, i) in currentExam.options" :key="i" class="option-btn"
              :class="{ selected: (eAnswers[currentExam.id] || []).includes(currentExam.type === 'judge' ? opt : letters[i]) }"
              @click="chooseExam(currentExam, currentExam.type === 'judge' ? opt : letters[i])">
              <span class="opt-key">{{ currentExam.type === 'judge' ? (i === 0 ? '✓' : '✗') : letters[i] }}</span>{{ opt }}
            </button>
          </div>
        </div>
      </section>

      <!-- 记录 -->
      <section v-else class="page">
        <div class="page-head"><h2>考试记录</h2><p>历史成绩、错题本与分类统计</p></div>
        <div class="card">
          <h3>考试历史</h3>
          <div v-if="!records.length" class="empty">还没有考试记录。</div>
          <div v-for="r in records" :key="r.id" class="record-row">
            <div><strong>{{ r.score.toFixed(1) }} 分</strong><span class="muted">{{ r.correct_count }}/{{ r.total_count }} 题 · {{ fmtTime(r.duration_sec) }} · {{ r.status === 'expired' ? '超时' : '已完成' }}</span></div>
            <div class="row-actions"><small class="muted">{{ new Date(r.submitted_at).toLocaleString() }}</small><button class="btn small" @click="openRecord(r.id)">详情</button></div>
          </div>
          <div class="pager">
            <button class="btn small" :disabled="recordPage <= 1" @click="recordPage--; loadRecords()">上一页</button>
            <span>共 {{ recordTotal }} 次考试</span>
            <button class="btn small" :disabled="recordPage * 10 >= recordTotal" @click="recordPage++; loadRecords()">下一页</button>
          </div>
        </div>

        <div v-if="recordDetail" class="card modal-card">
          <div class="row-actions"><h3>成绩详情</h3><button class="btn small" @click="recordDetail = null">关闭</button></div>
          <p>得分 {{ recordDetail.score.toFixed(1) }}，答对 {{ recordDetail.correct_count }}/{{ recordDetail.total_count }}</p>
          <div class="review-list">
            <div v-for="d in recordDetail.details" :key="d.id" class="review-item" :class="d.is_correct ? 'right' : 'wrong'">
              <div class="row-title"><span class="chip" :class="d.is_correct ? 'ok' : 'bad'">{{ d.is_correct ? '正确' : '错误' }}</span><span class="chip ghost">{{ d.category }}</span></div>
              <p>{{ d.stem }}</p>
              <small>你的答案：{{ formatAnswer(d, d.user_answer) }}</small>
              <small>正确答案：{{ formatAnswer(d, d.correct_answer) }}</small>
            </div>
          </div>
        </div>

        <div class="card">
          <h3>错题本 <span class="muted">（答错自动收集，连续答对 2 次自动标记掌握）</span></h3>
          <div class="filter-grid">
            <select v-model="wrongCategory" class="input"><option value="">全部分类</option><option v-for="c in categories" :key="c.value" :value="c.value">{{ c.value }}</option></select>
            <select v-model="wrongMastered" class="input"><option value="">全部状态</option><option value="0">待复习</option><option value="1">已掌握</option></select>
          </div>
          <div v-if="!wrongs.length" class="empty">当前条件下没有错题。</div>
          <div v-for="w in wrongs" :key="w.id" class="question-row">
            <div class="row-main">
              <div class="row-title"><span class="chip">{{ w.type_label }}</span><span class="chip ghost">{{ w.category }}</span><span v-if="w.mastered" class="chip ok">已掌握</span><span v-else class="chip bad">错 {{ w.wrong_count }} 次</span></div>
              <p :title="w.stem">{{ w.stem }}</p>
              <small>正确答案：{{ formatAnswer(w, w.answer) }}</small>
            </div>
            <div class="row-actions"><button class="btn small" @click="Object.assign(pConfig, { count: 10, type: '', difficulty: '', category: '', wrong_only: true }); activeTab = 'practice'; startPractice()">练习</button><button class="btn small danger" @click="removeWrong(w.id)">移除</button></div>
          </div>
          <div class="pager">
            <div class="pager-left">
              <button class="btn small" :disabled="wrongPage <= 1" @click="goWrongPage(-1)">上一页</button>
              <button class="btn small" :disabled="wrongPage >= wrongPages" @click="goWrongPage(1)">下一页</button>
              <span>第 {{ wrongPage }} / {{ wrongPages }} 页 · {{ wrongTotal }} 条错题</span>
            </div>
            <label>每页
              <select v-model.number="wrongPageSize" class="input compact" @change="wrongPage = 1; loadWrongs()">
                <option :value="10">10</option><option :value="20">20</option>
                <option :value="50">50</option><option :value="100">100</option>
              </select>
            </label>
          </div>
        </div>
      </section>
    </main>

    <nav class="bottom-nav" aria-label="移动端导航">
      <button v-for="t in tabs" :key="t.key" :class="{ active: activeTab === t.key }" @click="activeTab = t.key">
        <span>{{ t.icon }}</span>{{ t.label }}
      </button>
    </nav>

    <div v-if="qModal" class="overlay" @click.self="qModal = false">
      <div class="modal">
        <div class="row-actions"><h3>{{ qForm.id ? '编辑题目' : '新建题目' }}</h3><button class="btn small" @click="qModal = false">关闭</button></div>
        <div class="form-grid">
          <label>题型<select v-model="qForm.type" class="input"><option v-for="t in typeOptions" :key="t.value" :value="t.value">{{ t.label }}</option></select></label>
          <label>难度<select v-model="qForm.difficulty" class="input"><option v-for="d in diffOptions" :key="d.value" :value="d.value">{{ d.label }}</option></select></label>
          <label class="full">分类<input v-model="qForm.category" class="input" placeholder="例如：Go语言" /></label>
          <label class="full">题干<textarea v-model="qForm.stem" class="input" rows="3" placeholder="填空题用 ____ 表示空位"></textarea></label>
          <template v-if="qForm.type === 'single' || qForm.type === 'multiple'">
            <label v-for="i in 4" :key="i" class="full">选项 {{ letters[i-1] }}<input v-model="qForm.options[i-1]" class="input" /></label>
          </template>
          <label class="full">答案<input v-model="qForm.answer" class="input" placeholder="单选：A；多选：A,C；判断：正确；填空：北京|中国" /></label>
          <label class="full">解析<textarea v-model="qForm.analysis" class="input" rows="2"></textarea></label>
        </div>
        <button class="btn primary wide" @click="saveQuestion">保存</button>
      </div>
    </div>

    <div v-if="toast.show" class="toast" :class="toast.type">{{ toast.text }}</div>
  </div>
</template>
