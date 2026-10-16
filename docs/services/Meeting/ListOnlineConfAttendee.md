# ListOnlineConfAttendee

该接口用于查询指定会议的在线与会者信息

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/mmc/management/conferences/online/conf-attendee`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --conf_id
    required    string    query    会议ID
  --limit
    optional    integer    query    返回的与会者记录数，最大500条
  --offset
    optional    integer    query    记录数偏移
  --search_key
    optional    string    query    查询条件,支持third-account查询返回
```

## 请求示例

1. 执行 `hcloud Meeting ListOnlineConfAttendee --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting ListOnlineConfAttendee --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "conf_id": "value",
    "limit": 1,
    "offset": 1,
    "search_key": "value"
  }
}
```

```bash
hcloud Meeting ListOnlineConfAttendee --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].participant_id
    string    与会者标识
  data.[N].name
    string    与会者名称
  data.[N].call_number
    string    呼叫号码
  data.[N].role
    integer    会议中的角色，枚举值如下： 1：会议主席 0：普通与会者
  data.[N].third_account
    string    开放性场景标识第三方账号信息
  data.[N].account
    string    用户账号
  data.[N].user_id
    string    用户UUID
  offset
    integer    记录数偏移,第几条
  limit
    integer    每页的记录数
  count
    integer    总记录数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "data": [
    {
      "account": "Auto-5ee7fc8cc06d470db323f1c4ca4f914e",
      "call_number": "+86571353301597769",
      "name": "wusan",
      "participant_id": "afa4157fa71611ef8f3fc33c80df3afd",
      "role": 1,
      "third_account": "wusanliu",
      "user_id": "17486137a62f47138b01ca53e9e1de79"
    }
  ],
  "limit": 20,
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
  "error_code": "MMC.000000002",
  "error_msg": "Internal error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
