# ListEntitiesForPolicyV5

该接口可用于查询指定身份策略附加的所有实体。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`GET /v5/policies/{{policy_id}}/attached-entities`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --policy_id
    required    string    path    身份策略ID，长度为1到64个字符，只包含字母、数字和"-"的字符串。
  --entity_type
    optional    string    query    实体类型，包含user、 group 和 agency三种类型。
  --limit
    optional    integer    query    每页显示的条目数量，范围为1到200条，默认为100条。
  --marker
    optional    string    query    分页标记，长度为4到400个字符，只包含字母、数字、"+"、"/"、"="、"-"和"_"的字符串。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IAM ListEntitiesForPolicyV5/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM ListEntitiesForPolicyV5/v5 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "policy_id": "value"
  },
  "query": {
    "entity_type": "value",
    "limit": 1,
    "marker": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IAM ListEntitiesForPolicyV5/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policy_agencies.[N].agency_id
    string    委托或信任委托ID，长度为1到64个字符，只包含字母、数字和"-"的字符串。
  policy_agencies.[N].attached_at
    string    身份策略的附加时间。
  policy_groups.[N].group_id
    string    用户组ID，长度为1到64个字符，只包含字母、数字和"-"的字符串。
  policy_groups.[N].attached_at
    string    身份策略的附加时间。
  policy_users.[N].user_id
    string    IAM用户ID。
  policy_users.[N].attached_at
    string    身份策略的附加时间。
  page_info.next_marker
    string    如果存在，则表示还有后续的条目未显示在当前返回体中。请使用该值作为下一次请求的分页标记参数以获得下一页信息。请反复调用该接口直至该字段不存在。
  page_info.current_count
    integer    本页返回条目数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 3,
    "next_marker": "marker"
  },
  "policy_agencies": [
    {
      "agency_id": "string",
      "attached_at": "2023-09-25T09:29:06.817Z"
    }
  ],
  "policy_groups": [
    {
      "attached_at": "2023-09-25T09:29:06.817Z",
      "group_id": "string"
    }
  ],
  "policy_users": [
    {
      "attached_at": "2023-09-25T09:29:06.817Z",
      "user_id": "string"
    }
  ]
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
