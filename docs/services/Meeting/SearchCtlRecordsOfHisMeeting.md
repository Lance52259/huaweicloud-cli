# SearchCtlRecordsOfHisMeeting

该接口用于查询指定历史会议的会控记录。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/mmc/management/conferences/history/confCtlRecord`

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
  --confUUID
    required    string    query    会议UUID。
  --limit
    optional    integer    query    查询数量。默认值20，最大500条。
  --offset
    optional    integer    query    查询偏移量。默认为0。
  --userUUID
    optional    string    query    用户的UUID。
    > 该参数将废弃，请勿使用。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Meeting SearchCtlRecordsOfHisMeeting --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting SearchCtlRecordsOfHisMeeting --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "confUUID": "value",
    "limit": 1,
    "offset": 1,
    "userUUID": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Meeting SearchCtlRecordsOfHisMeeting --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  offset
    integer    查询偏移量。
  limit
    integer    每页的记录数。
  count
    integer    总记录数。
  data.[N].operateTime
    integer    操作时间（UTC时间，单位毫秒）。
  data.[N].operateSource
    string    操作来源。
  data.[N].operator
    string    操作者。
  data.[N].operateCode
    string    操作描述。
  data.[N].operationObject
    string    被操作对象。
  data.[N].operateResult
    string    操作结果。
  data.[N].detail
    string    详情。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 3,
  "data": [
    {
      "detail": "",
      "operateCode": "启动声控",
      "operateResult": "成功",
      "operateSource": "MCU",
      "operateTime": "1585711513321",
      "operator": "MCU"
    },
    {
      "detail": "",
      "operateCode": "关闭与会方麦克风",
      "operateResult": "成功",
      "operateSource": "MCU",
      "operateTime": "1585711520129",
      "operationObject": "67bb8fcf73c811ea990517eba19e344e",
      "operator": "MCU"
    },
    {
      "detail": "",
      "operateCode": "自动结束会议",
      "operateResult": "成功",
      "operateSource": "Conference System",
      "operateTime": "1585713370045",
      "operationObject": "autoStopConfAllLeft",
      "operator": "Conference System"
    }
  ],
  "limit": 10,
  "offset": 0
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
