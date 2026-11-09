# ListCustomModelProvidersByTags

根据标签过滤条件查询模型提供商列表。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/custom-model-providers/resource-instances/filter`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --limit
    optional    integer    query    **参数解释：**
    查询记录数。
    **约束限制：**
    必须为正整数。
    **取值范围：**
    1-100。
    **默认取值：**
    100。
  --offset
    optional    integer    query    **参数解释：**
    返回结果偏移量。
    **约束限制：**
    必须为非负整数。
    **取值范围：**
    0-100000。
    **默认取值：**
    0。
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

执行 `hcloud AgentArts ListCustomModelProvidersByTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ListCustomModelProvidersByTags --skeleton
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
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AgentArts ListCustomModelProvidersByTags --cli-profile=profileName --cli-jsonInput=request.json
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
  resources.[N].resource_id
    string    **参数解释：**
    网关ID，网关的唯一标识符。
    **取值范围：**
    匹配标准的UUID格式（8-4-4-4-12的十六进制数字串，由连字符分隔），符合正则条件^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$。
  resources.[N].resource_name
    string    **参数解释：**
    网关名称。
    **取值范围：**
    长度为 2-40 个字符，匹配以小写字母开头、以小写字母或数字结尾、中间可包含0到38个小写字母、数字或连字符的字符串，符合正则条件^[a-z][a-z0-9-]{0,38}[a-z0-9]$。
  resources.[N].tags.[N].key
    string    **参数解释：**
    标签键。
    **取值范围：**
    最大长度128个unicode字符，可用 UTF-8 格式表示的字母、数字和空格，以及以下字符：_ . : / = + - @。
  resources.[N].tags.[N].value
    string    **参数解释：**
    标签值。
    **取值范围：**
    最大长度255个unicode字符，可用 UTF-8 格式表示的字母、数字和空格，以及以下字符：_ . : / = + - @。
  resources.[N].resource_detail
    object    **参数解释：**
    资源详情，资源对象用于扩展。默认为空。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "resource_id": "f1e2d3c4-b5a6-9788-09a1-b2c3d4e5f6a7",
      "resource_name": "provider",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        }
      ]
    }
  ],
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
