<template>
  <transition name="back-to-top">
    <button
      v-show="visible"
      type="button"
      class="btn btn-white btn-to-top"
      aria-label="Back to top"
      @click="scrollToTop"
    >
      <i class="fa fa-chevron-up" aria-hidden="true"></i>
    </button>
  </transition>
</template>

<script>
export default {
  name: 'BackToTop',
  data() {
    return { visible: false }
  },
  mounted() {
    this.updateVisibility()
    window.addEventListener('scroll', this.updateVisibility)
  },
  beforeDestroy() {
    window.removeEventListener('scroll', this.updateVisibility)
  },
  methods: {
    updateVisibility() {
      this.visible = window.pageYOffset > 600
    },
    scrollToTop() {
      if ('scrollBehavior' in document.documentElement.style && !window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
        window.scrollTo({ top: 0, left: 0, behavior: 'smooth' })
      } else {
        window.scrollTo(0, 0)
      }
    },
  },
}
</script>

<style scoped>
.btn-to-top {
  position: fixed;
  right: 50px;
  bottom: 50px;
  z-index: 1000;
}

.back-to-top-enter-active,
.back-to-top-leave-active {
  transition: opacity .7s;
}

.back-to-top-enter,
.back-to-top-leave-to {
  opacity: 0;
}

@media (prefers-reduced-motion: reduce) {
  .back-to-top-enter-active,
  .back-to-top-leave-active {
    transition: none;
  }
}
</style>
