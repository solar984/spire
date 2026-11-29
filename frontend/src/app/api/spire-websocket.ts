import {SpireApi} from "@/app/api/spire-api";
import UserContext from "@/app/user/UserContext";

export class SpireWebsocket {
  private static socket: WebSocket | null = null
  private static retry: number | undefined
  private static listeners: {type: string, listener: EventListener}[] = []

  static connect() {
    if (this.socket) {
      return this.socket
    }

    window.clearTimeout(this.retry)
    const url = new URL(SpireApi.getBaseV1Path() + "/websocket", window.location.href)
    url.protocol = url.protocol === "https:" ? "wss:" : "ws:"
    const token = UserContext.getAccessToken()
    if (token) {
      url.searchParams.set("jwt", token)
    }

    const socket = new WebSocket(url.toString())
    this.socket = socket
    for (const {type, listener} of this.listeners) {
      socket.addEventListener(type, listener)
    }
    socket.onclose = () => {
      if (this.socket === socket) {
        this.socket = null
        this.retry = window.setTimeout(() => this.connect(), 1000)
      }
    }
    return socket
  }

  static addEventListener(type: string, listener: EventListener) {
    this.listeners.push({type, listener})
    this.socket?.addEventListener(type, listener)
  }

  static removeEventListener(type: string, listener: EventListener) {
    this.listeners = this.listeners.filter(l => l.type !== type || l.listener !== listener)
    this.socket?.removeEventListener(type, listener)
  }

  static close() {
    window.clearTimeout(this.retry)
    const socket = this.socket
    this.socket = null
    socket?.close()
  }
}
