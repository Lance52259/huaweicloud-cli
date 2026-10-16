# SetWebHookConfig

该接口用于管理员设置企业级会议事件订阅配置。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`POST /v1/mmc/management/webhook/link-config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud Meeting SetWebHookConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting SetWebHookConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "corpId": "value",
    "spId": "value",
    "subscriberId": "value",
    "subscriberKey": "value",
    "url": "value"
  }
}
```

```bash
hcloud Meeting SetWebHookConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
