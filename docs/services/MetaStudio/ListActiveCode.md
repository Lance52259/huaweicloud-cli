# ListActiveCode

该接口用于查询激活码列表。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/digital-human-chat/active-code`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-App-UserId
    optional    string    header    第三方用户ID。不允许输入中文。
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --robot_id
    required    string    query    应用ID。
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询。
```

## 请求示例

1. 执行 `hcloud MetaStudio ListActiveCode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ListActiveCode --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "robot_id": "value"
  }
}
```

```bash
hcloud MetaStudio ListActiveCode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  offset
    integer    与第一条数据的偏移量
  limit
    integer    页面大小
  count
    integer    总数量
  data.[N].active_code_id
    string    激活码ID。
  data.[N].active_code
    string    激活码。
  data.[N].robot_id
    string    应用ID。
  data.[N].room_id
    string    智能交互对话ID。
  data.[N].valid_period
    integer    有效天数（0表示长期有效）。
  data.[N].expire_time
    string    过期时间，格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
  data.[N].create_time
    string    创建时间，格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
  data.[N].update_time
    string    更新时间，格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "data": [
    {
      "active_code": "H7GW3T2E7",
      "active_code_id": "39b9cedccec1f19b33d8f7ce1a6d35b8",
      "create_time": "2023-09-01T06:34:21Z",
      "expire_time": "2023-09-04T06:34:21Z",
      "robot_id": "4d54xxxxxxc446249xxxxxxxxxx6526",
      "room_id": "41c86xxxxxx34253850af102cdxxxxxx",
      "update_time": "2023-09-01T06:34:21Z",
      "valid_period": 3
    }
  ],
  "limit": 10,
  "offset": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MSS.00000003",
  "error_msg": "Invalid parameter"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
