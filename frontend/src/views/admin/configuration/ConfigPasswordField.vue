<template>
  <div class="form-group col-md-6" role="group" :aria-label="label">
    <div class="mb-2">{{ label }}</div>
    <template v-if="value && value.clear">
      <span class="mr-2">Password will be cleared on save.</span>
      <button type="button" class="btn btn-light btn-sm" @click="cancel">Undo</button>
    </template>
    <template v-else-if="value">
      <input ref="replacement" type="password" class="form-control mb-2"
             :aria-label="'New ' + label.toLowerCase()" autocomplete="new-password"
             :value="value.replacement" @input="$emit('input', {replacement: $event.target.value})">
      <button type="button" class="btn btn-light btn-sm" @click="cancel">Cancel</button>
      <button v-if="currentPassword" type="button" class="btn btn-light btn-sm ml-1"
              @click="$emit('input', {clear: true})">Clear password</button>
    </template>
    <template v-else>
      <span class="mr-2">{{ currentPassword ? "Password configured" : "No password configured" }}</span>
      <button type="button" class="btn btn-light btn-sm" @click="edit">Change password</button>
      <button v-if="currentPassword" type="button" class="btn btn-light btn-sm ml-1"
              @click="revealed = !revealed">{{ revealed ? "Hide" : "Reveal" }}</button>
      <code v-if="revealed && currentPassword" class="d-block mt-2 text-break">{{ currentPassword }}</code>
    </template>
  </div>
</template>

<script>
export default {
  name: "ConfigPasswordField",
  props: {
    label: {type: String, required: true},
    currentPassword: String,
    value: Object,
  },
  data() {
    return {revealed: false}
  },
  methods: {
    edit() {
      this.revealed = false
      this.$emit("input", {replacement: ""})
      this.$nextTick(() => this.$refs.replacement.focus())
    },
    cancel() {
      this.$emit("input", undefined)
    },
  },
}
</script>
