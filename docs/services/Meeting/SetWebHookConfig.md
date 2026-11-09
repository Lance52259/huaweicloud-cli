# SetWebHookConfig

该接口用于管理员设置企业级会议事件订阅配置。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`POST /v1/mmc/management/webhook/link-config`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --subscriberId
    required    string    body    订阅者ID。
  --subscriberKey
    required    string    body    订阅者秘钥。
  --url
    required    string    body    订阅url。
    > 必须使用HTTPS。
  --corpId
    optional    string    body    企业ID。按企业注册回调时需要填写。
  --spId
    optional    string    body    SP ID。多租户场景下，按SP注册回调时需要填写。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Meeting SetWebHookConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting SetWebHookConfig --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "corpId": "string",
    "spId": "string",
    "subscriberId": "string",
    "subscriberKey": "string",
    "url": "string"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Meeting SetWebHookConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MMC.111071061",
  "error_msg": "PARAMETER_VERIFIED_FAIL"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "MMC.118000001",
  "error_msg": "USER_TOKEN_AUTH_FAILED"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "MMC.11070003",
  "error_msg": "CONF_EXCEPTION"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
