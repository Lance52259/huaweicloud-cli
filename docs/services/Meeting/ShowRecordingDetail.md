# ShowRecordingDetail

改接口用于查询某个会议录制的详情。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/mmc/management/conferences/record/files`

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
  --confUUID
    required    string    query    会议UUID(通过[[查询录制列表](https://support.huaweicloud.com/api-meeting/meeting_21_0048.html)](tag:hws)[[查询录制列表](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0048.html)](tag:hk)获取)。
  --userUUID
    optional    string    query    用户的UUID。
    > 该参数将废弃，请勿使用。
```

## 请求示例

1. 执行 `hcloud Meeting ShowRecordingDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting ShowRecordingDetail --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "confUUID": "value",
    "userUUID": "value"
  }
}
```

```bash
hcloud Meeting ShowRecordingDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  confUUID
    string    会议UUID。
  confID
    string    会议ID。
  url.[N]
    array<string>    录播观看地址。
  rcdTime
    integer    录制时长（单位秒）。
  rcdSize
    integer    录制文件大小（MB）。
  subject
    string    会议主题。
  scheduserName
    string    会议预订者名称。
  startTime
    string    会议开始时间。
  isDecodeFinish
    boolean    录制文件是否转码完成。
  decodeEndTime
    integer    录制文件预计转码完成时间。
  available
    boolean    录播文件是否可观看。
  recordAuthType
    integer    观看/下载录播的鉴权方式。
    - 0: 可通过链接观看/下载
    - 1: 企业用户可观看/下载
    - 2: 与会者可观看/下载
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "available": "true",
  "confID": "912731059",
  "confUUID": "7206baf3595411eab96df9726995e579",
  "decodeEndTime": "1582804614871",
  "isDecodeFinish": true,
  "rcdSize": 35,
  "rcdTime": 741,
  "recordAuthType": 2,
  "scheduserName": "金秘书",
  "startTime": "2020-02-27 11:29",
  "subject": "录播会议02",
  "url": [
    "https://vod.meeting.huaweicloud.com/rse/rse/html/play/Mediaxplay.html?rseid=00028\u0026recordId=00028847-8164-4c7c-8045-ea6b9a356c30\u0026token=f10c2e956cee7875291d4bdab9a8ff3e7f89856e0c743159\u0026confID=7206baf3595411eab96df9726995e579\u0026isSecure=true"
  ]
}
```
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
