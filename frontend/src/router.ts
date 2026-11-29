import Vue from 'vue'
import Router from 'vue-router'
import {ROUTE} from "@/routes";
import * as util from "util";
import {AppEnv} from "@/app/env/app-env";
import {EventBus} from "@/app/event-bus/event-bus";
import qs from "qs";

Vue.use(Router)

const router = new Router({
  mode: 'history',
  linkActiveClass: 'active',
  linkExactActiveClass: 'active',
  stringifyQuery: query => {
    let result = qs.stringify(query, {format: 'RFC1738'})
    return result ? ('?' + result) : ''
  },
  scrollBehavior(to, from, savedPosition) {
    if (to.meta && to.meta.title) {
      document.title = "[Spire] " + to.meta.title
    }
    if (savedPosition) return savedPosition
    if (to.hash) {
      const target = document.getElementById(to.hash.slice(1))
      if (target) target.scrollIntoView()
      return null
    }
    if (to.path !== from.path) return {x: 0, y: 0}
    return null
  },
  routes: [
    {
      path: '/',
      component: () => import('./components/layout/MainLayout.vue'),
      children: [
        {
          path: '',
          redirect: ROUTE.ADMIN_ROOT,
        },
        {
          path: ROUTE.RACE_VIEWER,
          component: () => import('./views/asset-viewers/RaceViewer.vue'),
          meta: {title: "Race Viewer"},
        },
        {
          path: ROUTE.COFFEE,
          component: () => import('./views/Coffee.vue'),
          meta: {title: "Coffee"},
        },
        {
          path: ROUTE.ITEM_VIEWER,
          component: () => import('./views/asset-viewers/ItemViewer.vue'),
          meta: {title: "Item Viewer"},
        },
        {
          path: ROUTE.ITEM_ICON_VIEWER,
          component: () => import('./views/asset-viewers/ItemIconViewer.vue'),
          meta: {title: "Item Icon Viewer"},
        },
        {
          path: ROUTE.SPELL_ANIMATION_VIEWER,
          component: () => import('./views/asset-viewers/SpellAnimationViewer.vue'),
          meta: {title: "Spell Animations"},
        },
        {
          path: ROUTE.PLAYER_ANIMATION_VIEWER,
          component: () => import('./views/asset-viewers/PlayerAnimationViewer.vue'),
          meta: {title: "Player Animation Viewer"},
        },
        {
          path: ROUTE.EMITTER_VIEWER,
          component: () => import('./views/asset-viewers/EmitterViewer.vue'),
          meta: {title: "Emitter Viewer"},
        },
        {
          path: '/test',
          component: () => import('./views/Test.vue'),
          meta: {title: "Test"},
        },
        {
          path: '/components',
          component: () => import('./views/Components.vue'),
          meta: {title: "Component Documentation"},
        },
        {
          path: ROUTE.RELEASES,
          component: () => import('./views/server-developer/Releases.vue'),
          meta: {title: "Releases"},
        },
        {
          path: util.format(ROUTE.RELEASE, ":version"),
          component: () => import('./views/server-developer/Release.vue'),
          meta: {title: "Release"},
        },
        {
          path: '/connections',
          component: () => import('./views/connections/Connections.vue'),
          meta: {title: "Manage Database Connections"},
        },
        {
          path: ROUTE.USER_MANAGEMENT,
          component: () => import('./views/user/UserManagement.vue'),
          meta: {title: "Manage Spire Users"},
        },
        {
          path: util.format(ROUTE.DATABASE_CONNECTION_AUDIT_LOG, ":connection"),
          component: () => import('./views/connections/AuditLog.vue'),
          meta: {title: "Audit Log"},
        },
        {
          path: '/calculators',
          component: () => import('./views/Calculators.vue'),
          meta: {title: "Calculators"},
        },
        {
          path: ROUTE.API_MODEL_RELATIONSHIP_EXPLORER,
          component: () => import('./views/api/ModelRelationshipExplorer.vue'),
          meta: {title: "API Model Relationship Explorer"},
        },
        {
          path: '/expansions',
          component: () => import('./views/Expansion.vue'),
          meta: {title: "Expansions"},
        },
      ]
    },

    // Admin
    {
      path: ROUTE.ADMIN_ROOT,
      component: () => import('./views/admin/layout/AdminLayout.vue'),
      children: [
        {
          path: '',
          component: () => import('./views/admin/Dashboard.vue'),
          meta: {title: "Dashboard"},
        },
        {
          path: 'players-online',
          component: () => import('./views/admin/PlayersOnline.vue'),
          meta: {title: "Players Online"},
        },
        {
          path: 'zones',
          component: () => import('./views/admin/ZoneServers.vue'),
          meta: {title: "Zone Servers"},
        },
        {
          path: ROUTE.ADMIN_CONFIG_DISCORD_CRASH_WEBHOOK,
          component: () => import('./views/admin/configuration/DiscordCrashWebhook.vue'),
          meta: {title: "Discord Crash Webhook"},
        },
        {
          path: ROUTE.ADMIN_DISCORD_WEBHOOK_SETTINGS,
          component: () => import('./views/admin/configuration/DiscordWebhooks.vue'),
          meta: {title: "Discord Webhook Settings"},
        },
        {
          path: ROUTE.ADMIN_CONFIG_SERVER_RULES,
          component: () => import('./views/admin/configuration/ServerRules.vue'),
          meta: {title: "Server Rules"},
        },
        {
          path: ROUTE.ADMIN_CONFIG_QUEST_HOT_RELOAD,
          component: () => import('./views/admin/configuration/QuestHotReload.vue'),
          meta: {title: "Quest Hot Reload Settings"},
        },
        {
          path: ROUTE.ADMIN_DATABASE_BACKUP,
          component: () => import('./views/admin/tools/DatabaseBackup.vue'),
          meta: {title: "Database Backup"},
        },
        {
          path: ROUTE.ADMIN_RELOAD,
          component: () => import('./views/admin/tools/ServerReload.vue'),
          meta: {title: "Server Reload API"},
        },
        {
          path: ROUTE.ADMIN_CONFIG_MOTD,
          component: () => import('./views/admin/configuration/Motd.vue'),
          meta: {title: "Message of the Day"},
        },
        {
          path: ROUTE.ADMIN_LOG_SETTINGS,
          component: () => import('./views/admin/configuration/LogSettings.vue'),
          meta: {title: "Log Settings"},
        },
        {
          path: ROUTE.ADMIN_CONFIG_PLAYER_EVENT_LOGS,
          component: () => import('./views/admin/player-event-logs/PlayerEventLogSettings.vue'),
          meta: {title: "Player Event Log Settings"},
        },
        {
          path: ROUTE.ADMIN_SERVER_CONFIG,
          component: () => import('./views/admin/configuration/ServerConfig.vue'),
          meta: {title: "Server Configuration"},
        },

        // tools
        {
          path: ROUTE.ADMIN_FILE_LOGS,
          component: () => import('./views/admin/FileLogs.vue'),
          meta: {title: "Server Logs"},
        },

        {
          path: ROUTE.ADMIN_BACKUPS,
          component: () => import('./views/admin/Backups.vue'),
          meta: {title: "Manual Backups"},
        },

        {
          path: ROUTE.ADMIN_TOOL_PLAYER_EVENT_LOGS,
          component: () => import('./views/admin/player-event-logs/PlayerEventLogs.vue'),
          meta: {title: "Player Event Logs Explorer"},
        },
        {
          path: '/admin/ws-poc',
          component: () => import('./views/admin/WebsocketPoc.vue'),
          meta: {title: "Websocket POC"},
        },
      ]
    },

    {
      path: '/break/',
      component: () => import('./views/Break.vue')
    },
    {
      path: '/logout',
      component: () => import('./views/Logout.vue')
    },
    {
      path: '/login',
      component: () => import('./views/Login.vue'),
      meta: {title: "Login"},
    },
    {
      path: ROUTE.SPIRE_INITIALIZE,
      component: () => import('./views/SpireInitialize.vue'),
      meta: {title: "Spire Setup"},
    },
    {
      path: '/fe-auth-callback',
      component: () => import('./views/AuthCallback.vue'),
      meta: {title: "Authentication Callback"},
    },
    {path: "*", redirect: ROUTE.ADMIN_ROOT},
  ]
})

// router middleware
router.beforeEach(async (to, from, next) => {
  // console.log("Middleware from [%s] to [%s]", from, to)
  // console.log(from)
  // console.log(to)

  if (typeof AppEnv.getEnv() !== 'undefined') {
    AppEnv.routeCheckSpireInitialized(to, router)
  }

  EventBus.$emit('ROUTE_CHANGE', to);

  next()
})

router.afterEach(async (to, from) => {
  setTimeout(() => {
    const inputs = document.getElementsByTagName("input");
    for (let i = 0; i < inputs.length; i++) {
      if (inputs[i].getAttribute("autofocus")) {
        inputs[i].focus();
        break;
      }
    }
  }, 1)
})

export default router;
