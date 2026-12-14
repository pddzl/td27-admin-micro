import { beforeEach, describe, expect, it, vi } from "vitest"
import { ldapLoginApi } from "@/api/sysManagement/login"

vi.mock("@/http/axios_n", () => ({ request: vi.fn() }))

const { request } = await import("@/http/axios_n")
const mockedRequest = vi.mocked(request)

const credentials = {
  username: "alice",
  password: "secret",
  captcha: "123456",
  captcha_id: "captcha-id"
}

beforeEach(() => {
  mockedRequest.mockReset()
})

describe("ldapLoginApi", () => {
  it("posts credentials to the LDAP login endpoint", async () => {
    mockedRequest.mockResolvedValue({ code: 0, msg: "ok", data: { token: "jwt" } })

    await ldapLoginApi(credentials)

    expect(mockedRequest).toHaveBeenCalledWith({
      url: "/ldap-login",
      method: "post",
      data: credentials
    })
  })
})
