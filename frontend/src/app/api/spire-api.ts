import axios from "axios";
import UserContext from "@/app/user/UserContext";
import Debug from "@/app/debug/debug";
import {ROUTE} from "@/routes";

export class SpireApi {
  static getBasePath() {
    return process.env.VUE_APP_BACKEND_BASE_URL && process.env.NODE_ENV !== 'production' ?
      process.env.VUE_APP_BACKEND_BASE_URL :
      window.location.origin
  }

  static getBaseV1Path() {
    return this.getBasePath() + "/api/v1"
  }

  static getAxiosConfig() {
    let spireAxiosConfig = <any>{
      baseURL: this.getBaseV1Path()
    }

    if (UserContext.getAccessToken() !== "") {
      spireAxiosConfig.headers = {'Authorization': 'Bearer ' + UserContext.getAccessToken()}
    }

    return spireAxiosConfig
  }

  static getAccessTokenQueryString() {
    const token = this.getAccessToken()
    return token !== '' ? {'jwt': token} : {}
  }

  private static getAccessToken() {
    return UserContext.getAccessToken()
  }

  static cfg() {
    return [
      this.getOpenApiConfig(),
      this.getBaseV1Path(),
      spireAxios
    ]
  }

  private static getOpenApiConfig() {
    let openApiConfig      = <any>{baseOptions: SpireApi.getAxiosConfig()}
    openApiConfig.basePath = this.getBaseV1Path()

    return openApiConfig
  }

  static newAxiosWithConfig() {
    // @ts-ignore
    let client = axios.create(this.getAxiosConfig())

    client.interceptors.request.use(x => {
      // @ts-ignore
      x.meta                  = x.meta || {}
      // @ts-ignore
      x.meta.requestStartedAt = Date.now()

      // ${x.baseURL}
      Debug.log(`[Request Start] [${x.url}]`)

      return x
    })

    client.interceptors.response.use(response => {
      // @ts-ignore
      Debug.log(`[Request End] [${Date.now() - response.config.meta.requestStartedAt} ms] [${response.config.url}]`)
      return response
    }, error => {
      const response = error.response
      const message = response?.data?.error
      const invalidToken = typeof message === "string" && message.includes("invalid or expired jwt")
      if (invalidToken) {
        UserContext.deleteAccessToken()
      }
      if (invalidToken || response?.status === 401) {
        window.location.href = ROUTE.LOGIN
      }
      return Promise.reject(error)
    })

    return client
  }

  static v1() {
    return spireAxios
  }

  static reloadAxios() {
    spireAxios = SpireApi.newAxiosWithConfig()
  }
}

// singleton - we don't want to create a new instance every single time
// helpers are invoked
let spireAxios = SpireApi.newAxiosWithConfig()
