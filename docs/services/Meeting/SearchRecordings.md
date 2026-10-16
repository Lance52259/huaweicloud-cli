# SearchRecordings

该接口用于查询会议录制列表。管理员可以查询本企业内所有的录制，普通用户仅能查询自己创建的会议的录制。不带查询参数时，默认查询权限范围内的录制。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/mmc/management/record/files`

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
  --endDate
    required    integer    query    查询的截止时间戳（单位毫秒）。
  --startDate
    required    integer    query    查询的起始时间戳（单位毫秒）。
  --limit
    optional    integer    query    查询数量。默认是20，最大500条。
  --offset
    optional    integer    query    指定返回的页面索引。该值必须大于0。
    default: 0
  --queryAll
    optional    boolean    query    是否查询企业下所有用户的历史会议。
    * true：查询所有用户的会议录制
    * false：仅查询管理员自己的会议录制
    > 仅对企业管理员生效。
  --searchKey
    optional    string    query    查询条件。会议主题、会议预约人和会议ID等可作为搜索内容。
  --sortType
    optional    string    query    查询结果排序类型。
    - ASC_StartTIME：按录制开始时间升序排序
    - DSC_StartTIME：按录制开始时间降序排序
  --userUUID
    optional    string    query    用户的UUID。
    > 仅管理员有权限查询本企业其他用户的会议录制；普通帐号该字段无效，只能查询自己的。
```

## 请求示例

1. 执行 `hcloud Meeting SearchRecordings --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting SearchRecordings --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "endDate": 1,
    "limit": 1,
    "offset": 1,
    "queryAll": true,
    "searchKey": "value",
    "sortType": "value",
    "startDate": 1,
    "userUUID": "value"
  }
}
```

```bash
hcloud Meeting SearchRecordings --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  offset
    integer    查询偏移量。
  limit
    integer    每页的记录数。
  count
    integer    总记录数。
  data.[N].confUUID
    string    会议UUID。
  data.[N].confID
    string    会议ID。
  data.[N].url.[N]
    array<string>    录播观看地址。
  data.[N].rcdTime
    integer    录制时长（单位秒）。
  data.[N].rcdSize
    integer    录制文件大小（MB）。
  data.[N].subject
    string    会议主题。
  data.[N].scheduserName
    string    会议预订者名称。
  data.[N].startTime
    string    会议开始时间。
  data.[N].isDecodeFinish
    boolean    录制文件是否转码完成。
  data.[N].decodeEndTime
    integer    录制文件预计转码完成时间。
  data.[N].available
    boolean    录播文件是否可观看。
  data.[N].recordAuthType
    integer    观看/下载录播的鉴权方式。
    - 0: 可通过链接观看/下载
    - 1: 企业用户可观看/下载
    - 2: 与会者可观看/下载
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 3,
  "data": [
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
    },
    {
      "available": "true",
      "confID": "912731059",
      "confUUID": "994eb0dc595311ea96aa558817f2e896",
      "decodeEndTime": "1582803369300",
      "isDecodeFinish": true,
      "rcdSize": 12,
      "rcdTime": 340,
      "recordAuthType": 2,
      "scheduserName": "金秘书",
      "startTime": "2020-02-27 11:23",
      "subject": "录播会议01",
      "url": [
        "https://vod.meeting.huaweicloud.com/rse/rse/html/play/Mediaxplay.html?rseid=00028\u0026recordId=00028397-428f-4a7b-8fb6-cf7429dc761d\u0026token=d4d78fbaaa1b24aedec3571ac007ea50beaa288f63603aa9\u0026confID=994eb0dc595311ea96aa558817f2e896\u0026isSecure=true"
      ]
    },
    {
      "available": "true",
      "confID": "912731059",
      "confUUID": "8402d614595211eab1ac0bea481dde1e",
      "decodeEndTime": "1582803031607",
      "isDecodeFinish": true,
      "rcdSize": 2,
      "rcdTime": 398,
      "recordAuthType": 2,
      "scheduserName": "金秘书",
      "startTime": "2020-02-27 11:15",
      "subject": "录播会议",
      "url": [
        "https://vod.meeting.huaweicloud.com/rse/rse/html/play/Mediaxplay.html?rseid=00028\u0026recordId=00028a4c-8258-4d5c-9fa7-c5b27609d8a6\u0026token=44a3413303867ff70bcce9f453e4d89553b43e97e534c0c1\u0026confID=8402d614595211eab1ac0bea481dde1e\u0026isSecure=true"
      ]
    }
  ],
  "limit": 20,
  "offset": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MMC.111070001",
  "error_msg": "CONF_BAD_REQUEST"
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
