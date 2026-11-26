# ListAuraSqlSessions

查询SQL Session列表。
输入workspace_id，endpoint_name（可选），status（可选），session_id（可选），start_time（可选），end_time（可选）,分页查询参数limit和marker；输出SQL会话列表，包含会话id、会话创建时间、结束时间、会话状态等信息。
此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/aura-sessions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --workspace_id
    required    string    path    **参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --endpoint_name
    required    string    query    **参数解释**：通过name检索Endpoint的参数。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --end_time
    optional    integer    query    **参数解释**：statement记录列表查询结束时间，该时间为statement创建时间，时间戳，单位：秒。
    **约束限制**：不涉及。
    **取值范围**：1~2147483647。
    **默认取值**：不涉及。
  --endpoint_id
    optional    string    query    **参数解释**：通过ID检索Endpoint的参数。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --limit
    optional    integer    query    **参数解释**：指定每一页返回的最大条目数。
    **约束限制**：不涉及。
    **取值范围**：1~100。
    **默认取值**：10。
  --marker
    optional    string    query    **参数解释**：上一页中最后一条记录id，查询第一页时传空值。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --session_id
    optional    string    query    **参数解释**：会话ID。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --start_time
    optional    integer    query    **参数解释**： statement记录列表查询起始时间，该时间为statement创建时间，时间戳，单位：秒。
    **约束限制**：不涉及。
    **取值范围**：1~2147483647。
    **默认取值**：不涉及。
  --status
    optional    string    query    **参数解释**：状态过滤，支持一种状态查询，默认查询所有。
    **约束限制**：不涉及。
    **取值范围**：
      - RUNNING：运行中。
      - CLOSED：已关闭。
      - WAITING：等待中。
      - CREATING：创建中。
      - FAIL：失败。
    **默认取值**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake ListAuraSqlSessions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake ListAuraSqlSessions --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "workspace_id": "value"
  },
  "query": {
    "end_time": 1,
    "endpoint_id": "value",
    "endpoint_name": "value",
    "limit": 1,
    "marker": "value",
    "session_id": "value",
    "start_time": 1,
    "status": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake ListAuraSqlSessions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  next_marker
    string    **参数解释**：下一页查询marker值，若为空表示当前已是最后一页。
    **取值范围**：不涉及。
  total
    integer    **参数解释**：总数。
    **取值范围**：1~2147483647。
  sessions.[N].session_id
    string    **参数解释**：Session的ID。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、连字符。
  sessions.[N].status
    string    **参数解释**：SQL会话状态。
    **取值范围**： 
      - RUNNING：运行中。
      - CLOSED：已关闭。
      - WAITING：等待中。
      - CREATING：创建中。
      - FAIL：失败。
  sessions.[N].create_time
    string    **参数解释**：session创建时间。
    **取值范围**：不涉及。
  sessions.[N].error.error_code
    string    **参数解释**：错误码。
    **取值范围**：长度为8~36个字符。
  sessions.[N].error.error_msg
    string    **参数解释**：错误描述。
    **取值范围**：长度为2~512个字符。
  sessions.[N].error.solution_msg
    string    **参数解释**：解决方案。
    **取值范围**：长度为0~4096个字符。
  sessions.[N].start_time
    string    **参数解释**：开始时间。
    **取值范围**：不涉及。
  sessions.[N].end_time
    string    **参数解释**：结束时间。
    **取值范围**：不涉及。
  sessions.[N].wait_timeout
    integer    **参数解释**：会话排队超时时间（秒）。
    **取值范围**：不涉及。
  sessions.[N].max_retry_times
    integer    **参数解释**：异步创建会话最大重试次数。
    **取值范围**：不涉及。
  sessions.[N].priority
    integer    **参数解释**：会话优先级。
    **取值范围**：不涉及。
  sessions.[N].endpoint_info.id
    string    **参数解释**：端点ID。
    **取值范围**：长度为1~64个字符，支持大小写英文字母、数字、连字符。
  sessions.[N].endpoint_info.name
    string    **参数解释**：Endpoint名称。
    **约束限制**：不涉及。
    **取值范围**：长度为1~128个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "sessions": [
    {
      "create_time": "2025-07-22T08:42:39.000+00:00",
      "endpoint_info": {
        "id": "0470d220-aaaa-410e-a417-0d69a0215683",
        "name": "test2"
      },
      "session_id": "284888e2-c36f-4bec-9b24-e5bf0b386ab0",
      "status": "RUNNING"
    },
    {
      "create_time": "2025-07-22T06:13:47.000+00:00",
      "endpoint_info": {
        "id": "0470d220-aaaa-410e-a417-0d69a0215683",
        "name": "test2"
      },
      "session_id": "4e4b2770-702f-48b7-9737-db107cf63e24",
      "status": "CLOSED"
    }
  ],
  "total": 15
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIDataLake.00092031",
  "error_msg": "Invalid parameter name",
  "solution_msg": "Please enter parameters in the correct format."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AIDataLake.00090030",
  "error_msg": "Unauthorized requests.",
  "solution_msg": "Check permissions and retry after authorization."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AIDataLake.00090009",
  "error_msg": "The resource not exists.",
  "solution_msg": "Please try to use correct info."
}
```
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "common.00000500",
  "error_msg": "internal error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
