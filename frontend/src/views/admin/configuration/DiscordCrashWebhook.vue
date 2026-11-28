<template>
  <div>
    <eq-window title="Crash Logs">

      <div
        class="row justify-content-center"
        style="position: absolute; top: 0%; z-index: 9999999; width: 100%"
      >
        <div class="col-4">
          <info-error-banner
            style="width: 100%"
            :slim="true"
            :notification="notification"
            :error="error"
            @dismiss-error="error = ''"
            @dismiss-notification="notification = ''"
            class="mt-3"
          />
        </div>
      </div>

      <div v-if="loaded" class="form-group col-md-12 mb-0 p-0">
        <label class="form-label">Crash Logs Webhook</label>
        <small class="d-block text-muted">
          When a process crash occurs, Spire will send crash logs to this webhook
        </small>

        <input
          type="text"
          class="form-control mt-3"
          placeholder="https://discord.com/api/webhooks/xxx/xxx"
          v-model="inputs[webhookField]" :disabled="saving"
        />

        <button type="submit" class="btn btn-sm mt-3 btn-dark ml-auto" :disabled="saving" @click="submitServerConfig()">
          <i class="fe fe-save"></i>
          Save
        </button>
      </div>
    </eq-window>

  </div>
</template>

<script>
import EqWindow        from "@/components/eq-ui/EQWindow.vue";
import InfoErrorBanner from "@/components/InfoErrorBanner.vue";
import {loadGameFields, fieldInputs, saveGameFields, configSaveError} from "@/app/api/game-config";

export default {
  components: { InfoErrorBanner, EqWindow },
  data() {
    return {
      original: {},
      inputs: {},
      webhookField: "web-admin.discord.crash_log_webhook",
      saving: false,
      loaded: false,

      // notification / errors
      notification: "",
      error: "",
    }
  },
  async created() {
    try {
      this.original = await loadGameFields("discord")
      this.inputs = fieldInputs(this.original)
      this.loaded = true
    } catch (error) {
      this.error = error.response?.data?.error || "Could not load the crash webhook."
    }
  },
  methods: {
    async submitServerConfig() {
      if (this.saving) return
      this.saving = true
      this.error = this.notification = ""
      try {
        const { saved, changes } = await saveGameFields(this.original, this.inputs)
        this.original = saved
        this.notification = changes.length ? "Crash webhook saved." : "No changes to save."
      } catch (error) {
        this.error = configSaveError(error)
      } finally {
        this.saving = false
      }
    }
  }
}
</script>
