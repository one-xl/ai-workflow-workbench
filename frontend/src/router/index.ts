import { createRouter, createWebHistory } from 'vue-router'
import WorkflowList from '../views/WorkflowList.vue'
import WorkflowCreate from '../views/WorkflowCreate.vue'
import WorkflowCanvas from '../views/WorkflowCanvas.vue'
import ModelProviders from '../views/ModelProviders.vue'
import ExecutionLogs from '../views/ExecutionLogs.vue'
import PromptTemplates from '../views/PromptTemplates.vue'
import Artifacts from '../views/Artifacts.vue'
import Templates from '../views/Templates.vue'
import Login from '../views/Login.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/login', component: Login },
    { path: '/', component: WorkflowList },
    { path: '/workflows/new', component: WorkflowCreate },
    { path: '/workflows/:id', component: WorkflowCanvas },
    { path: '/workflows/:id/contexts', component: () => import('../views/WorkflowContexts.vue') },
    { path: '/workflows/:id/contracts', component: () => import('../views/WorkflowContracts.vue') },
    { path: '/workflows/:id/audit', component: () => import('../views/WorkflowAudit.vue') },
    { path: '/model-providers', component: ModelProviders },
    { path: '/execution-logs', component: ExecutionLogs },
    { path: '/prompt-templates', component: PromptTemplates },
    { path: '/artifacts', component: Artifacts },
    { path: '/templates', component: Templates },
    { path: '/dashboard', component: () => import('../views/Dashboard.vue') }
  ]
})

router.beforeEach((to, from, next) => {
  const token = localStorage.getItem('token')
  if (!token && to.path !== '/login') {
    next('/login')
  } else {
    next()
  }
})

export default router

