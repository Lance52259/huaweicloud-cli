# CreateAuthorizationToken

调用该接口，通过获取响应消息头的X-Swr-Dockerlogin的值及响应消息体的host值，可生成增强型登录指令,注：此接口只支持IAM新平面的调用方式。

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`POST /v2/manage/utils/authorizationtoken`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud SWR CreateAuthorizationToken --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  auths.{*}.auth
    string    Base64加密的认证信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "auths": {
    "swr.xxx": {
      "auth": "Y24tbm9ydGg******hhMTgzMGVmN2RhZjJm"
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
