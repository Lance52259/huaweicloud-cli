# ListAuraSessionStatementRecords

查询指定Session下的SQL执行记录。
输入workspace_id，session_id，statement_id（可选），status（可选），分页查询参数limit和marker；输出此会话下SQL执行记录。
此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/aura-sessions/{{session_id}}/statements`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --session_id
    required    string    path    **参数解释**：会话ID。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --workspace_id
    required    string    path    **参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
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
  --statement_id
    optional    string    query    **参数解释**：statement id。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --status
    optional    string    query    **参数解释**：状态过滤，支持一种状态查询，默认查询所有。
    **约束限制**：不涉及。
    **取值范围**：
      - CANCELED：已取消。
      - FAILED：失败。
      - SUCCESSFUL：成功。
      - RUNNING：运行中。
      - SUBMITTED：已提交。
      - ERROR：错误。
    **默认取值**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake ListAuraSessionStatementRecords --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake ListAuraSessionStatementRecords --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "session_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "statement_id": "e74ca346-xxxx-xxxx-b602-0b64dbbb8587",
    "status": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake ListAuraSessionStatementRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  records.[N].statement_id
    string    **参数解释**：statement id。
    **取值范围**：长度为1~36的英文字母、数字、连字符和下划线的组合。
  records.[N].statement_content
    string    **参数解释**：查询语句。
    **取值范围**：不涉及。
  records.[N].create_time
    string    **参数解释**：创建时间，时间戳，单位：毫秒。
    **取值范围**：不涉及。
  records.[N].status
    string    **参数解释**：状态。
    **取值范围**： 
      - CANCELED：取消。
      - FAILED：失败。
      - SUCCESSFUL：成功。
      - RUNNING：运行中。
      - SUBMITTED：提交。
      - ERROR：错误。
  records.[N].user_name
    string    **参数解释**：用户名称。
    **取值范围**：长度为1~64个字符，支持大小写英文字母、数字、下划线。
  current_count
    integer    **参数解释**：本次查询记录总数。
    **取值范围**：1~2147483647。
  next_marker
    string    **参数解释**：下一页查询marker值，若为空表示当前已是最后一页。
    **取值范围**：长度为1~64个字符，支持大小写英文字母、数字、连字符。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "records": [
    {
      "create_time": "2025-07-22T08:44:00.000+00:00",
      "statement_content": "select 1",
      "statement_id": "4272****02409",
      "status": "FAILED",
      "user_name": "example"
    },
    {
      "create_time": "2025-07-22T08:43:58.000+00:00",
      "statement_content": "select 1",
      "statement_id": "ba5e****78fd",
      "status": "SUCCESSFUL",
      "user_name": "example"
    }
  ],
  "total": 2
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
