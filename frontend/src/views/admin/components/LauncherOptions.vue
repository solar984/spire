<template>
  <div>


    <fieldset :key="formVersion" :disabled="saving || !ready">
    <table
      class="eq-table bordered mb-0"
    >
      <thead class="eq-table-floating-header">
      <tr>
        <td class="font-weight-bold p-3">Options</td>
      </tr>
      </thead>

      <tbody>
      <tr>
        <td>
          <eq-checkbox
            :fade-when-not-true="true"
            class="d-inline-block mr-3"
            :true-value="true"
            :false-value="false"
            :value="launcher.runSharedMemory"
            @input="saveOption('runSharedMemory', $event)"
          />
          Run Shared Memory (Recommended)
        </td>
      </tr>
      <tr>
        <td>
          <eq-checkbox
            :fade-when-not-true="true"
            class="d-inline-block mr-3"
            :true-value="true"
            :false-value="false"
            :value="launcher.runUcs"
            @input="saveOption('runUcs', $event)"
          />
          Run UCS (Optional)
        </td>
      </tr>
      <tr>
        <td>
          <eq-checkbox
            :fade-when-not-true="true"
            class="d-inline-block mr-3"
            :true-value="true"
            :false-value="false"
            :value="launcher.runLoginserver"
            @input="saveOption('runLoginserver', $event)"
          />
          Run Loginserver (Optional)
        </td>
      </tr>
      <tr>
        <td>
          <eq-checkbox
            :fade-when-not-true="true"
            class="d-inline-block mr-3"
            :true-value="true"
            :false-value="false"
            :value="launcher.runQueryServ"
            @input="saveOption('runQueryServ', $event)"
          />
          Run QueryServ (Optional)
        </td>
      </tr>
      </tbody>
    </table>


    <div class="mb-3 mt-4">
      Static Zones

      <b-form-group class="mt-3">
        <!-- Prop `add-on-change` is needed to enable adding tags vie the `change` event -->
        <b-form-tags
          id="tags-component-select"
          :value="staticZones"
          @input="saveOption('staticZones', $event.join(','))"
          size="lg"
          tag-pills
          variant="success"
          class="mb-2"
          add-on-change
          no-outer-focus
        >
          <template v-slot="{ tags, inputAttrs, inputHandlers, disabled, removeTag }">
            <ul v-if="tags.length > 0" class="list-inline d-inline-block mb-2">
              <li v-for="tag in tags" :key="tag" class="list-inline-item">
                <b-form-tag
                  @remove="removeTag(tag)"
                  :title="tag"
                  :disabled="disabled"
                  variant="success"
                >{{ tag }}
                </b-form-tag>
              </li>
            </ul>
            <b-form-select
              v-bind="inputAttrs"
              v-on="inputHandlers"
              :disabled="disabled || availableOptions.length === 0"
              :options="availableOptions"
              class="mr-3"
            >
              <template
                #first
              >
                <!-- This is required to prevent bugs with Safari -->
                <option disabled value="">Choose a zone...</option>
              </template>
            </b-form-select>
          </template>
        </b-form-tags>
      </b-form-group>


      <div class="mt-3">
        <div>
          Min Zone Processes (Ready)
        </div>

        <div>
          <p class="text-muted">
            This is the number of zones that Spire will attempt to keep running <b>without</b> players. For example: if
            you have 10 zones with players in it and your minZoneProcesses is set to 10, you will have 20 total zones
            booted.
          </p>
        </div>
        <b-form-input
          type="number"
          :value="launcher.minZoneProcesses"
          @change="saveOption('minZoneProcesses', Number($event))"
        />
      </div>

      <div class="mt-3">
        <div>
          Days to keep log files (7 days default)
        </div>

        <div>
          <p class="text-muted">
            Files older than this will be deleted periodically. Set to -1 to disable.
          </p>
        </div>
        <b-form-input
          type="number"
          :value="launcher.deleteLogFilesOlderThanDays"
          @change="saveOption('deleteLogFilesOlderThanDays', Number($event))"
        />
      </div>

    </div>
    </fieldset>
    <div v-if="error" role="alert" class="text-danger">{{ error }}</div>
  </div>
</template>

<script>
import {Zones}    from "@/app/zones";
import {SpireApi} from "@/app/api/spire-api";
import EqCheckbox from "@/components/eq-ui/EQCheckbox.vue";

export default {
  name: 'LauncherOptions',
  components: { EqCheckbox },
  props: ['launcherConfig'],
  data() {
    return {
      availableZoneOptions: [],
      saving: false,
      formVersion: 0,
      error: ""
    }
  },
  async created() {
    const zones = await Zones.getZones()
    this.availableZoneOptions = zones.map(zone => zone.short_name)
  },
  computed: {
    launcher() { return this.launcherConfig },
    ready() { return typeof this.launcher.minZoneProcesses === 'number' },
    staticZones() { return this.launcher.staticZones ? this.launcher.staticZones.split(',') : [] },
    availableOptions() {
      return this.availableZoneOptions.filter(opt => !this.staticZones.includes(opt))
    }
  },
  methods: {
    async saveOption(name, value) {
      if (this.saving || value === this.launcher[name]) return
      this.saving = true
      this.error = ""
      try {
        const r = await SpireApi.v1().post('admin/launcherconfig', { [name]: value })
        this.$emit('saved', r.data)
      } catch (e) {
        this.formVersion++
        this.error = e.response?.data || "Could not save launcher option"
      } finally {
        this.saving = false
      }
    }
  }
}
</script>

<style scoped>

</style>
