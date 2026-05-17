import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/login', component: () => import('../views/Login.vue') },
    { path: '/', component: () => import('../views/WorkflowList.vue') },
    { path: '/workflows/new', component: () => import('../views/WorkflowCreate.vue') },
    { path: '/workflows/:id', component: () => import('../views/WorkflowCanvas.vue') },
    { path: '/workflows/:id/contexts', component: () => import('../views/WorkflowContexts.vue') },
    { path: '/workflows/:id/contracts', component: () => import('../views/WorkflowContracts.vue') },
    { path: '/workflows/:id/audit', component: () => import('../views/WorkflowAudit.vue') },
    { path: '/model-providers', component: () => import('../views/ModelProviders.vue') },
    { path: '/execution-logs', component: () => import('../views/ExecutionLogs.vue') },
    { path: '/prompt-templates', component: () => import('../views/PromptTemplates.vue') },
    { path: '/artifacts', component: () => import('../views/Artifacts.vue') },
    { path: '/templates', component: () => import('../views/Templates.vue') },
    { path: '/dashboard', component: () => import('../views/Dashboard.vue') },
    { path: '/orchestrator', component: () => import('../views/OrchestratorConfig.vue') },
    { path: '/model-plunger', component: () => import('../views/model-plunger/ModelPlungerEmbed.vue') }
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
