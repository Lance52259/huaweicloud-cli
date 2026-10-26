# CancelRecurringSubMeeting

该接口用于取消周期性会议的子会议。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`DELETE /v1/mmc/management/conferences/cyclesubconf`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --X-Authorization-Type
    optional    string    header    标识是否为第三方portal过来的请求。
    > 该参数将废弃，请勿使用。
  --X-Site-Id
    optional    string    header    用于区分到哪个HCSO站点鉴权。
    > 该参数将废弃，请勿使用。
  --conferenceID
    required    string    query    会议ID。
  --type
    optional    integer    query    取消会议操作类型。默认已召开的会议不能取消。
    * 1：需要结束正在召开的会议
  --userUUID
    optional    string    query    用户的UUID。
    > 该参数将废弃，请勿使用。
  --cycleSubConfIDs.[N]
    required    array<string>    body    待删除的子会议UUID列表。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Meeting CancelRecurringSubMeeting --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting CancelRecurringSubMeeting --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cycleSubConfIDs": [
      {}
    ]
  },
  "query": {
    "conferenceID": "value",
    "type": 1,
    "userUUID": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Meeting CancelRecurringSubMeeting --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MMC.111070005",
  "error_msg": "CONF_DATA_NOT_FOUND"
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
