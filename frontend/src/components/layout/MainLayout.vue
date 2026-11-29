<template>
  <div>
    <dashboard-navbar></dashboard-navbar>

    <div class="main-content">
      <content-area>
        <router-view></router-view>
      </content-area>
    </div>

    <dashboard-footer></dashboard-footer>

    <back-to-top/>
  </div>
</template>

<script lang="ts">
import DashboardFooter from './Footer.vue'
import DashboardHeader from './Header.vue'
import DashboardNavbar from './Navbar.vue'
import BackToTop from './BackToTop.vue'
import ContentArea from "@/components/layout/ContentArea.vue";

export default {
  components: {
    ContentArea,
    DashboardFooter,
    DashboardHeader,
    DashboardNavbar,
    BackToTop
  },
}
</script>

<style>
/*body {*/
/*  background: url('~@/assets/img/spire-wall.jpg');*/
/*  background-repeat: no-repeat;*/
/*  background-size: cover;*/
/*  background-attachment: fixed;*/
/*}*/
</style>
