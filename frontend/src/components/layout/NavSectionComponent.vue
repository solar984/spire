<template>
  <li class="nav-item">
    <router-link v-if="config.to" :to="config.to" :exact="config.exact" class="nav-link">
      <i v-if="config.labelIcon" :class="config.labelIcon"></i>{{ config.label }}
    </router-link>
    <template v-else>
      <button type="button" class="nav-link btn btn-link w-100 text-left"
              :aria-expanded="String(expanded)" :aria-controls="navId" @click="expanded = !expanded">
        <i :class="config.labelIcon"></i>{{ config.label }}
        <i class="fe ml-auto" :class="expanded ? 'fe-chevron-up' : 'fe-chevron-down'" aria-hidden="true"></i>
      </button>
      <ul v-show="expanded" :id="navId" class="nav nav-sm flex-column">
        <li v-for="nav in config.navs" :key="nav.to">
          <a v-if="nav.external" class="nav-link" :href="nav.to">
            <i v-if="nav.icon" :class="nav.icon"></i>{{ nav.title }}
          </a>
          <router-link v-else class="nav-link" :to="nav.to" exact>
            <i v-if="nav.icon" :class="nav.icon"></i>{{ nav.title }}
          </router-link>
        </li>
      </ul>
    </template>
  </li>
</template>

<script>
export default {
  name: "NavSectionComponent",
  props: {config: {type: Object, required: true}},
  data() { return {expanded: false} },
  computed: {
    navId() { return "sidebar-" + this.config.label.toLowerCase().replace(/[^a-z0-9]+/g, "-") }
  },
  watch: {
    '$route.fullPath': {
      immediate: true,
      handler() {
        const links = this.config.navs || []
        if (links.some(link => {
          if (link.external) return false
          const target = this.$router.resolve(link.to).route
          return target.path === this.$route.path &&
            Object.keys(target.query).every(key => target.query[key] === this.$route.query[key])
        })) this.expanded = true
      }
    }
  }
}
</script>
