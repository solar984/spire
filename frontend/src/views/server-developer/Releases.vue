<template>
  <div>
    <app-loader :is-loading="loading"/>
    <eq-window v-if="!loading" title="Crash reports by server version" class="p-3">
      <p v-if="error">{{ error }}</p>
      <p v-else-if="!versions.length">No crash reports recorded.</p>
      <table v-else class="eq-table bordered eq-highlight-rows">
        <thead>
          <tr>
            <th>Server version</th>
            <th>Unique crashes</th>
            <th>Unique resolved</th>
            <th>Total crashes</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="version in versions" :key="version.server_version">
            <td>
              <router-link :to="releasePath(version.server_version)">{{ version.server_version }}</router-link>
            </td>
            <td>{{ version.unique }}</td>
            <td>{{ version.resolved }}</td>
            <td>{{ version.crash_count }}</td>
          </tr>
        </tbody>
      </table>
    </eq-window>
  </div>
</template>

<script>
import EqWindow from "@/components/eq-ui/EQWindow.vue";
import {SpireApi} from "@/app/api/spire-api";
import {ROUTE} from "@/routes";
import {format} from "util";

export default {
  name: "Releases",
  components: {EqWindow},
  data() {
    return {loading: true, versions: [], error: ""}
  },
  methods: {
    releasePath(version) {
      return format(ROUTE.RELEASE, encodeURIComponent(version))
    },
  },
  async mounted() {
    try {
      const {data} = await SpireApi.v1().get("analytics/server-crash-report/counts")
      const fingerprints = new Map()
      for (const row of data.unique_crash_counts || []) {
        const counts = fingerprints.get(row.server_version) || {unique: 0, resolved: 0}
        counts.unique++
        if (row.resolved_count > 0) counts.resolved++
        fingerprints.set(row.server_version, counts)
      }
      this.versions = (data.crash_report_counts || []).map(row => ({
        ...row, ...(fingerprints.get(row.server_version) || {unique: 0, resolved: 0}),
      })).sort((a, b) => b.server_version.localeCompare(a.server_version))
    } catch {
      this.error = "Could not load crash reports."
    } finally {
      this.loading = false
    }
  },
}
</script>
