<template>
  <nav
    class="navbar navbar-vertical sidebar-admin fade-in fixed-left navbar-expand-md navbar-dark navbar-vibrant"
    style="overflow-y: overlay"
    id="sidebar"
    @click.self="expandNavbar()"
  >
    <div
      style="position: inherit; top: 50%; left: 10px; display: none"
      @click="expandNavbar()"
      id="collapse-nav-chevron"
    >
      <i
        class="fa fa-chevron-right navbar-chevron"
        style="font-size: 40px; color: white; position: relative;"
      ></i>
    </div>

    <div class="container-fluid navbar-contents">

      <!-- Toggler -->
      <button
        class="navbar-toggler" type="button" data-toggle="collapse" data-target="#sidebarCollapse"
        aria-controls="sidebarCollapse" aria-expanded="false" aria-label="Toggle navigation"
      >
        <span class="navbar-toggler-icon"></span>
      </button>

      <router-link class="ml-3 mt-3" to="/">
        <h1 class="text-center eq-header small-mobile">
          Spire
        </h1>
      </router-link>

      <div class="navbar-user d-md-none">
        <div class="dropdown">
          <a
            href="#" id="sidebarIcon" class="dropdown-toggle" role="button" data-toggle="dropdown" aria-haspopup="true"
            aria-expanded="false"
          >
            <div :class="'avatar avatar-sm ' + (isUserLoggedIn() ? 'avatar-online' : '')">
              <img
                :src="getUserAvatar()"
                class="avatar-img rounded-circle" alt="..."
              >
            </div>
          </a>
          <navbar-dropdown-menu menu-right="1"/>
        </div>
      </div>

      <div class="collapse navbar-collapse" id="sidebarCollapse">
        <div v-if="isAppLocal()">
          <h6 class="navbar-heading mt-3">Admin</h6>
          <ul class="navbar-nav mb-md-3">
            <nav-section-component v-for="nav in adminNavs" :key="nav.label" :config="nav"/>
          </ul>
        </div>
        <h6 class="navbar-heading">Reference</h6>
        <ul class="navbar-nav mb-md-3">
          <nav-section-component v-for="nav in referenceNavs" :key="nav.label" :config="nav"/>
        </ul>

        <h6 class="navbar-heading" v-if="appVersion">
          Version ({{ appEnv }}) {{ appVersion }}
        </h6>

        <ul class="navbar-nav mb-md-3">
          <li class="nav-item">
            <a href="#" class="nav-link" data-toggle="modal" @click="openSearch()">
              <i class="fe fe-search mr-2"></i>
              Nav Search (Ctrl + K)
            </a>
          </li>
        </ul>

        <!-- Push content down -->
        <div class="mt-auto"></div>

        <!-- User (md) -->
        <div class="navbar-user d-none d-md-flex" id="sidebarUser">
          <navbar-user-settings-cog/>

          <!-- Dropup -->
          <div class="dropup">

            <!-- Toggle -->
            <a
              href="#" id="sidebarIconCopy" class="dropdown-toggle" role="button" data-toggle="dropdown"
              aria-haspopup="true" aria-expanded="false"
            >
              <div class="avatar avatar-sm avatar-online">
                <img
                  :src="getUserAvatar()"
                  class="avatar-img rounded-circle" alt="..."
                >
              </div>
            </a>

            <!-- Menu -->
            <navbar-dropdown-menu/>

          </div>

          <!-- Icon -->
          <a
            href="javascript:void(0)"
            class="navbar-user-link"
            @click="collapseNavbar"
          >
              <span class="icon">
                <i class="fe fe-menu"></i>
              </span>
          </a>

        </div>

        <!-- Active Database Connection Status -->
        <db-connection-status-pill/>

      </div> <!-- / .navbar-collapse -->
    </div>
  </nav>
</template>

<script>

import NavbarDropdownMenu     from "@/components/layout/NavbarDropdownMenu";
import NavbarUserSettingsCog  from "@/components/layout/NavbarUserSettingsCog";
import UserContext            from "@/app/user/UserContext";
import NavSectionComponent    from "@/components/layout/NavSectionComponent";
import {ROUTE}                from "@/routes";
import {EventBus}             from "@/app/event-bus/event-bus";
import {AppEnv}               from "@/app/env/app-env";
import {Navbar}               from "@/app/navbar";
import DbConnectionStatusPill from "@/components/DbConnectionStatusPill";
import {SpireApi}             from "@/app/api/spire-api";

export default {
  computed: {
    referenceNavs() {
      return [this.calculatorNav, this.viewerNav, this.componentNav, this.spireApiNav]
    },
  },
  components: { DbConnectionStatusPill, NavSectionComponent, NavbarDropdownMenu, NavbarUserSettingsCog },
  data() {
    return {

      user: null,
      appEnv: AppEnv.getEnv(),
      appVersion: AppEnv.getVersion(),
      adminNavs: [
        { label: "Server Admin", labelIcon: "ra ra-eye-shield mr-1", to: ROUTE.ADMIN_ROOT, exact: true },
        { label: "Players Online", labelIcon: "ra ra-double-team mr-1", to: ROUTE.ADMIN_PLAYERS_ONLINE },
        { label: "Zone Servers", labelIcon: "ra ra-tower mr-1", to: ROUTE.ADMIN_ZONE_SERVERS },
        { label: "Backups", labelIcon: "fa fa-download mr-1", to: ROUTE.ADMIN_BACKUPS },
        {
          label: "Configuration",
          labelIcon: "fa fa-cog mr-1",
          navs: [
            { title: "Server Config", to: ROUTE.ADMIN_SERVER_CONFIG, icon: "fa fa-cog mr-1" },
            {
              title: "Crash Webhooks",
              to: ROUTE.ADMIN_CONFIG_DISCORD_CRASH_WEBHOOK,
              icon: "ra ra-fire mr-1"
            },
            { title: "MOTD", to: ROUTE.ADMIN_CONFIG_MOTD, icon: "ra ra-wooden-sign mr-1" },
            {
              title: "Quest Hot Reload",
              to: ROUTE.ADMIN_CONFIG_QUEST_HOT_RELOAD,
              icon: "ra ra-alien-fire mr-1"
            },
            { title: "Server Rules", to: ROUTE.ADMIN_CONFIG_SERVER_RULES, icon: "ra ra-interdiction mr-1" },
          ]
        },
        {
          label: "Database",
          labelIcon: "fa fa-database mr-1",
          navs: [
            {
              title: "Database Config",
              to: ROUTE.ADMIN_SERVER_CONFIG + '?s=Database',
              icon: "fa fa-cog mr-1",
              exact: true
            },
            { title: "Database Backups", to: ROUTE.ADMIN_DATABASE_BACKUP, icon: "fa fa-download mr-1" },
          ]
        },
        {
          label: "Logs",
          labelIcon: "ra ra-telescope mr-1",
          navs: [
            { title: "Discord Webhooks", to: ROUTE.ADMIN_DISCORD_WEBHOOK_SETTINGS, icon: "fa fa-cog mr-1" },
            { title: "File Logs", to: ROUTE.ADMIN_FILE_LOGS, icon: "fe fe-book mr-1" },
            { title: "Log Settings", to: ROUTE.ADMIN_LOG_SETTINGS, icon: "ra ra-scroll-unfurled mr-1" },
            { title: "Player Event Settings", to: ROUTE.ADMIN_CONFIG_PLAYER_EVENT_LOGS, icon: "fa fa-cog mr-1" },
            { title: "Player Event Log Viewer", to: ROUTE.ADMIN_TOOL_PLAYER_EVENT_LOGS, icon: "ra ra-telescope mr-1" },
          ]
        },
        {
          label: "Reloading (Global)",
          labelIcon: "fa fa-refresh mr-1",
          to: ROUTE.ADMIN_RELOAD
        },

      ],
      viewerNav: {
        label: "Viewers",
        labelIcon: "ra ra-bleeding-eye mr-1",
        navs: [
          { title: "Race Viewer", to: ROUTE.RACE_VIEWER, icon: "ra ra-monster-skull mr-1" },
          { title: "Item Model Viewer", to: ROUTE.ITEM_VIEWER, icon: "ra ra-crossed-swords mr-1" },
          { title: "Item Icon Viewer", to: ROUTE.ITEM_ICON_VIEWER, icon: "ra ra-burning-eye mr-1" },
          {
            title: "Player Animations",
            to: ROUTE.PLAYER_ANIMATION_VIEWER,
            icon: "ra ra-player-dodge mr-1",
          },
          { title: "Emitter Viewer", to: ROUTE.EMITTER_VIEWER, icon: "ra  ra-droplet-splash mr-1" },
          { title: "Spell Animations", to: ROUTE.SPELL_ANIMATION_VIEWER, icon: "ra ra-dragon mr-1" }
        ]
      },
      spireApiNav: {
        label: "Spire API Docs",
        labelIcon: "ra ra-book mr-1",
        navs: [
          {
            title: "Swagger API",
            to: SpireApi.getBasePath() + '/swagger/index.html', external: true,
            icon: "ra ra-monster-skull mr-1"
          },
          {
            title: "Model Relationship Explorer",
            to: ROUTE.API_MODEL_RELATIONSHIP_EXPLORER,
            icon: "ra ra-kaleidoscope mr-1"
          },
        ]
      },
      componentNav: {
        label: "Components",
        labelIcon: "ra ra-burst-blob mr-1",
        navs: [
          { title: "Facial Appearance", to: "/components#facial-appearance" },
          { title: "Progress Bars", to: "/components#progress-bars" },
          { title: "Page Headers", to: "/components#page-headers" },
          { title: "Range Visual", to: "/components#range-visual" },
          { title: "Item Preview", to: "/components#item-preview" },
          { title: "Spell Icons", to: "/components#spell-icons" },
          { title: "Spell Preview", to: "/components#spell-preview" },
          { title: "NPC Card Preview", to: "/components#npc-card-preview" },
          { title: "NPC Special Abilities", to: "/components#npc-special-abilities" },
          { title: "Table", to: "/components#table" },
          { title: "Tabs", to: "/components#tabs" },
          { title: "Form Elements", to: "/components#form-elements" },
          { title: "Windows", to: "/components#windows" }
        ]
      },
      calculatorNav: {
        label: "Calculators",
        labelIcon: "ra ra-cog mr-1",
        navs: [
          { title: "Race Calculator", to: "/calculators#race-bitmask-calculator", icon: "ra ra-eye-monster mr-1" },
          { title: "Class Calculator", to: "/calculators#class-bitmask-calculator", icon: "ra ra-lion mr-1" },
          { title: "Deity Calculator", to: "/calculators#deity-bitmask-calculator", icon: "ra ra-venomous-snake mr-1" },
          {
            title: "Client Version Calculator",
            to: "/calculators#client-version-calculator",
            icon: "ra ra-lever mr-1"
          },
          {
            title: "Expansions Calculator",
            to: "/calculators#expansions-bitmask-calculator",
            icon: "ra ra-lever mr-1"
          },
          { title: "Augment Type Calculator", to: "/calculators#augment-type-calculator", icon: "ra ra-sapphire mr-1" },
          {
            title: "Inventory Slot Calculator",
            to: "/calculators#inventory-slot-calculator",
            icon: "ra ra-eye-shield mr-1"
          },
          { title: "Special Abilities Calculator", to: "/calculators#npc-special-abilities", icon: "ra ra-lion mr-1" },
        ]
      },

    }
  },
  created() {
    EventBus.$on("HIDE_NAVBAR", this.toggleNavbarCollapse);
    EventBus.$on("APP_ENV_LOADED", this.handleAppEnvLoaded);
  },
  destroyed() {
    EventBus.$off("HIDE_NAVBAR", this.toggleNavbarCollapse);
    EventBus.$off("APP_ENV_LOADED", this.handleAppEnvLoaded);
  },

  async mounted() {
    this.user = await UserContext.getUser()

    this.parseNinjaKeys()
  },

  methods: {

    openSearch() {
      const ninja = document.querySelector('ninja-keys')
      setTimeout(() => {
        ninja.open();
      }, 1)
    },

    parseNinjaKeys() {
      const groups = this.isAppLocal() ? [...this.adminNavs, ...this.referenceNavs] : this.referenceNavs
      const keys = []
      for (const group of groups) {
        for (const link of group.navs || [group]) {
          const title = link.title ? `[${group.label}] ${link.title}` : group.label
          keys.push({
            id: title, title,
            handler: () => {
              if (link.external) window.location.assign(link.to)
              else this.$router.push(link.to).catch(() => {})
            }
          })
        }
      }
      document.querySelector('ninja-keys').data = keys.sort((a, b) => a.title.localeCompare(b.title))
    },

    isAppLocal() {
      return AppEnv.isAppLocal()
    },

    isUserLoggedIn() {
      return this.user && this.user.avatar && this.user.avatar.length > 0
    },

    getUserAvatar() {
      if (this.user && this.user.avatar && this.user.avatar.length > 0) {
        return this.user.avatar
      }

      return require('@/assets/img/spire.png')
    },

    handleAppEnvLoaded() {
      this.appEnv      = AppEnv.getEnv();
      this.appVersion  = AppEnv.getVersion();
      this.parseNinjaKeys()
    },
    expandNavbar() {
      Navbar.expand()
    },
    collapseNavbar() {
      Navbar.collapse()
    },
    toggleNavbarCollapse() {
      Navbar.toggleCollapse()
    },
    hideNavbarAfterClick() {
      const sidebar = document.getElementById("sidebarCollapse")
      if (sidebar) {
        sidebar.classList.remove("show");
      }
    },
  },
  watch: {
    $route() {
      this.hideNavbarAfterClick()
    }
  }
}
</script>
