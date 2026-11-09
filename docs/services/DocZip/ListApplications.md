# ListApplications

租户可通过该接口获取租户下所有应用的信息列表。其中租户ID就是用户的账号ID。

- 云服务：DocZip（DocZip）
- 接口版本：v1
- 请求方式：`GET /v1/tenants/application/list`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --tenant_id
    required    string    header    **参数解释**：
    租户ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    [1-50]个字符。
    **默认取值**：
    不涉及。
  --application_name
    optional    string    query    **参数解释**：
    应用名称，不传入则返回全部未失效应用。
    **约束限制**：
    不涉及。
    **取值范围**：
    [1-200]个字符。
    **默认取值**：
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    单页数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    [1-100]。
    **默认取值**：
    20。
  --offset
    optional    integer    query    **参数解释**：
    页码。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    1。
  --status
    optional    integer    query    **参数解释**：
    应用状态，不传入则返回全部未失效应用。
    **约束限制**：
    不涉及。
    **取值范围**：
    - 0：待发布。
    - 1：已发布，生效状态。
    - 2：已发布，失效状态。
    **默认取值**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DocZip ListApplications --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DocZip ListApplications --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "application_name": "value",
    "limit": 1,
    "offset": 1,
    "status": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DocZip ListApplications --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  application_list.[N].id
    string    **参数解释**：
    应用编码。
    **取值范围**：
    [1-256]字符。
  application_list.[N].name
    string    **参数解释**：
    应用名称。
    **取值范围**：
    [1-200]字符。
  application_list.[N].icon
    string    **参数解释**：
    应用图标URL，当前仅支持预置应用图标，取值为0~9的数字，分别标识第1到第10张预置图标。
    **取值范围**：
    [1-200]字符。
  application_list.[N].description
    string    **参数解释**：
    应用描述。
    **取值范围**：
    [1-200]字符。
  application_list.[N].release_note
    string    **参数解释**：
    发布说明。
    **取值范围**：
    [1-500]字符。
  application_list.[N].created_at
    string    **参数解释**：
    [创建时间。格式为YYYY-MM-DD HH:mm:ss。例如：2023-11-24 17:35:25。](tag:his)
    [创建时间。UTC时间。格式为YYYY-MM-DD HH:mm:ss。例如：2023-11-24 17:35:25。](tag:hws)
    **取值范围**：
    不涉及。
  application_list.[N].updated_at
    string    **参数解释**：
    [更新时间。格式为YYYY-MM-DD HH:mm:ss。例如：2023-11-24 17:35:25。](tag:his)
    [更新时间。UTC时间。格式为YYYY-MM-DD HH:mm:ss。例如：2023-11-24 17:35:25。](tag:hws)
    **取值范围**：
    不涉及。
  application_list.[N].create_user_id
    string    **参数解释**：
    创建用户ID。
    **取值范围**：
    [1-50]个字符。
  application_list.[N].update_user_id
    string    **参数解释**：
    更新用户ID。
    **取值范围**：
    [1-50]个字符。
  application_list.[N].release_state
    integer    **参数解释**：
    应用状态。
    **取值范围**：
    - 0：待发布。
    - 1：已发布，生效状态。
    - 2：已发布，失效状态。
  application_list.[N].version
    string    **参数解释**：
    版本号。
    **取值范围**：
    [1-50]个字符。
  total
    integer    **参数解释**：
    总数。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"application_list\": [{\n    \"id\": \"20250122101541561-VAHZ-3KO44W3AN\",\n    \"name\": \"成都博物馆\",\n    \"icon\": \"1\",\n    \"description\": \"成都博物馆APP\",\n    \"release_note\": null,\n    \"created_at\": \"2025-01-22 15:15:50\",\n    \"updated_at\": \"2025-01-22 15:15:50\",\n    \"create_user_id\": \"ee6cb418cee047efa21b4d9ffbc816d0\",\n    \"update_user_id\": \"ee6cb418cee047efa21b4d9ffbc816d0\",\n    \"create_user_name\": \"wuming\",\n    \"update_user_name\": \"wumingshi\",\n    \"release_state\": 0,\n    \"version\": \"-1\"\n  },\n]\n  \"total\": 1\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
