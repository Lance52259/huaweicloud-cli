# SearchStatisticUserInfo

该接口用于查询企业内用户数据统计：
* 查询会议用户登录数据，按日/按月统计。
* 查询会议用户激活数据，按日/按月统计。
* 查询会议用户登录设备数据，按日/按月统计。
> 仅旗舰版企业/标准版企业的企业管理员有权限查询。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/metrics/dashboard/statistic/user/info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --category
    required    string    query    查询分类，取值：
    * user_login_info: 用户登录数据
    * user_activate_info: 用户激活数据
    * user_login_device_info: 用户登录设备数据
  --endTime
    required    string    query    查询时间范围的结束时间，格式根据timeUnit的取值而定。
    * timeUnit = D，格式：yyyy-MM-dd，此情况下startTime与endTime间隔最多31日
    * timeUnit = M，格式：yyyy-MM，此情况下startTime与endTime间隔最多12个月
  --startTime
    required    string    query    查询时间范围的开始时间，格式根据timeUnit的取值而定。
    * timeUnit = D，格式：yyyy-MM-dd，此情况下startTime与endTime间隔最多31日
    * timeUnit = M，格式：yyyy-MM，此情况下startTime与endTime间隔最多12个月
  --timeUnit
    required    string    query    查询时间维度，取值：
    * D: 按日查询
    * M: 按月查询
  --limit
    optional    integer    query    查询的条目数量。
    * 取值：1-500，默认值为20
  --offset
    optional    integer    query    查询偏移量。
    * 取值：大于等于0，默认值为0
    * 大于等于最大条目数量，则返回最后一页数据，页数根据总条目数和limit计算得出
```

## 请求示例

1. 执行 `hcloud Meeting SearchStatisticUserInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting SearchStatisticUserInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "category": "value",
    "endTime": "value",
    "limit": 1,
    "offset": 1,
    "startTime": "value",
    "timeUnit": "value"
  }
}
```

```bash
hcloud Meeting SearchStatisticUserInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总记录数。
  limit
    integer    查询条目数量。
  offset
    integer    查询偏移量。
  data.[N].time
    string    日期/月份。
  data.[N].userLoginCount
    string    登录用户数。
    category = user_login_info时有效。
  data.[N].userPCLoginCount
    string    PC端登录用户数。
    category = user_login_info时有效。
  data.[N].userMobileLoginCount
    string    移动端登录用户数。
    category = user_login_info时有效。
  data.[N].userActivatedCount
    string    激活用户数。
    category = user_activate_info时有效。
  data.[N].userLoginDevicesName
    string    用户登录设备名称。
    category = user_login_device_info时有效。
  data.[N].userLoginDevicesCount
    string    用户登录设备数。
    category = user_login_device_info时有效。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 4,
  "data": [
    {
      "time": "2021-03-19",
      "userLoginDevicesCount": "177",
      "userLoginDevicesName": "安卓"
    },
    {
      "time": "2021-03-20",
      "userLoginDevicesCount": "178",
      "userLoginDevicesName": "Windows"
    },
    {
      "time": "2021-03-20",
      "userLoginDevicesCount": "178",
      "userLoginDevicesName": "ios"
    },
    {
      "time": "2021-03-20",
      "userLoginDevicesCount": "178",
      "userLoginDevicesName": "安卓"
    }
  ],
  "limit": 10,
  "offset": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MBI.104000001",
  "error_msg": "The mandatory parameter is missing."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "MBI.0000000004",
  "error_msg": "Illegal request."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "MBI.104030001",
  "error_msg": "Insufficient permissions, non-flagship enterprise."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "MBI.105000001",
  "error_msg": "The server is busy."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
