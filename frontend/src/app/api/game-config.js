import {SpireApi} from "@/app/api/spire-api";

export async function loadGameFields(section) {
  const response = await SpireApi.v1().get("admin/serverconfig/fields", { params: { section } })
  return response.data
}

// Inputs display text. Keep the actual JSON types and absent fields in the
// original snapshot for conflict detection, including null versus "".
function displayValue(path, value) {
  if (path === "server.world.telnet.enabled") return String(value) === "true" ? "true" : "false"
  return value == null ? "" : String(value)
}

export function fieldInputs(original) {
  const inputs = {}
  for (const [path, value] of Object.entries(original)) {
    inputs[path] = displayValue(path, value)
  }
  return inputs
}

export async function saveGameFields(original, inputs) {
  const saved = { ...original }
  const changes = []
  for (const path of new Set([...Object.keys(original), ...Object.keys(inputs)])) {
    const before = original[path]
    if (inputs[path] === undefined) {
      changes.push({ path, before, remove: true })
      delete saved[path]
    } else {
      const value = String(inputs[path])
      if (value === displayValue(path, before)) continue
      changes.push({ path, before, value })
      saved[path] = value
    }
  }
  if (changes.length) await SpireApi.v1().post("admin/serverconfig", { changes })
  return { saved, changes }
}

export function configSaveError(error) {
  const reason = error.response?.data?.error || "Could not save game configuration."
  return error.response?.status === 409 ? reason + ". Reload the page to review the current value." : reason
}
