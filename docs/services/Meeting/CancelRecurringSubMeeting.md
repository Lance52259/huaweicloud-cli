# CancelRecurringSubMeeting

该接口用于取消周期性会议的子会议。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`DELETE /v1/mmc/management/conferences/cyclesubconf`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud Meeting CancelRecurringSubMeeting --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting CancelRecurringSubMeeting --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud Meeting CancelRecurringSubMeeting --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
