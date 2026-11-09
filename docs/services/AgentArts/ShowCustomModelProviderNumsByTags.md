# ShowCustomModelProviderNumsByTags

根据标签查询模型提供商数量。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/custom-model-providers/resource-instances/count`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --matches.[N].key
    optional    string    body    **参数解释：**
    搜索字段，key为要匹配的字段。
    **约束限制：**
    当前只支持按照网关名称resource_name过滤资源。
    **取值范围：**
    固定为resource_name。
    **默认取值：**
    resource_name。
  --matches.[N].value
    optional    string    body    **参数解释：**
    搜索匹配值，用于与网关名称做搜索。
    **约束限制：**
    支持前缀搜索，如果value为空字符串精确匹配（不存在资源名称为空的情况，因此此类情况会返回空列表）。
    **取值范围：**
    最大长度255个unicode字符。 
    **默认取值：**
    不涉及。
  --tags.[N].key
    optional    string    body    **参数解释：**
    标签键。
    **约束限制：**
    key不能为空或者空字符串，不能为空格。
    **取值范围：**
    最大长度128个unicode字符。 
    **默认取值：**
    不涉及。
  --tags.[N].values.[N]
    optional    array<string>    body    **参数解释：**
    标签值列表。
    **约束限制：**
    如果values为空列表，则表示查询任意value。value之间为或的关系。
    **取值范围：**
    数组长度0-20，每个值最大长度255个unicode字符。
    **默认取值：**
    不涉及。
  --without_any_tag
    optional    boolean    body    **参数解释：**
    是否查询所有不带标签的资源。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：查询所有不带标签的资源，此时忽略 “tags”字段；
    - false：返回所有资源或按“tags”、“matches”等条件过滤。
    **默认取值：**
    false。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AgentArts ShowCustomModelProviderNumsByTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ShowCustomModelProviderNumsByTags --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "matches": [
      {
        "key": "resource_name",
        "value": "string"
      }
    ],
    "tags": [
      {
        "key": "key1",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": true
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AgentArts ShowCustomModelProviderNumsByTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    **参数解释：**
    总记录数。
    **取值范围：**
    非负整数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total_count": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.02000001",
  "error_msg": "invalid parameters"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AgentArts.02000002",
  "error_msg": "Authentication failed: invalid token"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "IAM.0082",
      "error_msg": "Authentication information is incorrect or you have no permissions"
    }
  ],
  "encoded_authorization_message": "eyJlcnJvciI6ICJVbmF1dGhvcml6ZWQifQ==",
  "error_code": "AgentArts.02000003",
  "error_msg": "Authentication failed: you have no permission of IAM"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AgentArts.02000004",
  "error_msg": "Resource not found"
}
```
### 错误响应示例（HTTP 429）

```json
{
  "error_code": "AgentArts.02000005",
  "error_msg": "Too many requests: please retry later"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.02000006",
  "error_msg": "System error. Please retry."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
