# ListCoreSpaceJobs

分页列出指定Space下的异步任务

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/core/spaces/{{space_id}}/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --space_id
    required    string    path    **参数解释：** 
    记忆库 ID，唯一标识一个记忆库，可以通过AgentArts智能体记忆库控制台或者记忆库查询接口获取。
    **约束限制：**
    仅支持字母、数字和中划线。
    **取值范围：**
    匹配标准的UUID格式（8-4-4-4-12的十六进制数字串，由连字符分隔），符合正则条件^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$。
    **默认取值：**
    不涉及。
  --job_name
    optional    string    query    **参数解释：**
    按任务名称过滤（模糊匹配）。
    **约束限制：**
    长度不超过128个字符，支持[待补充]字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --limit
    optional    integer    query    **参数解释：**
    每页返回的记录数量（条），用于分页查询。
    **约束限制：**
    不涉及。
    **取值范围：**
    1-100。
    **默认取值：**
    20。
  --offset
    optional    integer    query    **参数解释：**
    偏移量（条），用于分页查询时指定起始位置，从0开始。
    **约束限制：**
    不涉及。
    **取值范围：**
    0-100000。
    **默认取值：**
    0。
  --status
    optional    string    query    **参数解释：**
    按任务执行状态过滤异步任务。
    **约束限制：**
    不涉及。
    **取值范围：**
    - running: 执行中
    - success: 成功
    - failed: 失败
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud AgentArts ListCoreSpaceJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ListCoreSpaceJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "space_id": "value"
  },
  "query": {
    "job_name": "value",
    "limit": 1,
    "offset": 1,
    "status": "value"
  }
}
```

```bash
hcloud AgentArts ListCoreSpaceJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  jobs.[N].id
    string    **参数解释：**
    异步任务 ID，唯一标识一个异步任务，可通过创建异步任务的接口返回获取。
    **取值范围：**
    不涉及。
  jobs.[N].job_name
    string    **参数解释：**
    异步任务名称，标识任务的类型。
    **取值范围：**
    - create_space: 创建记忆库
    - update_network: 更新网络配置
    - [待补充]: 其他任务类型
  jobs.[N].status
    string    **参数解释：**
    异步任务的当前执行状态。
    **取值范围：**
    - running: 执行中
    - success: 成功
    - failed: 失败
  jobs.[N].created_at
    string    **参数解释：**
    记录的创建时间，由系统自动生成，格式为 ISO 8601（YYYY-MM-DDTHH:mm:ssZ）。
    **取值范围：**
    不涉及。
  jobs.[N].updated_at
    string    **参数解释：**
    记录的最近更新时间，由系统自动更新，格式为 ISO 8601（YYYY-MM-DDTHH:mm:ssZ）。
    **取值范围：**
    不涉及。
  size
    integer    **参数解释：**
    当前页返回的任务数量（条）。
    **取值范围：**
    不涉及。
  total
    integer    **参数解释：**
    任务总数（条）。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "created_at": "string",
      "id": "string",
      "job_name": "string",
      "status": "running",
      "updated_at": "string"
    }
  ],
  "size": 0,
  "total": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 429）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
