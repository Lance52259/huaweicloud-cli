# ListCoreRuntimeEndpoints

该接口用于根据运行时ID查询某一个具体的Agent运行时下的访问方式列表。支持分页查询。
**适用场景：**
根据Agent运行时ID查询该运行时的访问方式列表。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/core/runtimes/{{runtime_id}}/endpoints`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --runtime_id
    required    string    path    运行时ID，用于唯一标识一个Agent运行时实例。
  --limit
    optional    integer    query    **参数解释**： 
    每页记录数，默认值为10。
    **约束限制**:
    不涉及。
    **取值范围**：
    10 - 100
    **默认取值**:
    10
  --offset
    optional    integer    query    **参数解释**： 
    分页起始页码，默认值为1。
    **约束限制**:
    不涉及。
    **取值范围**：
    1 - 1000
    **默认取值**:
    1
  --tag_key_exists
    optional    string    query    **参数解释**： 
    需要匹配的包含该标签名称的资源, 多个值通过重复参数名传递，如：tag_key_exists=env&tag_key_exists=team。
    **约束限制**:
    支持批量查询多个标签名，最多支持10个标签。
    **取值范围**：
    最小数量 1，最大数量 10
    **默认取值**:
    不涉及。
  --tag_key_matches
    optional    string    query    **参数解释**： 
    需要匹配的包含该标签的资源，需要和tag_value_matches条件配合使用，tag_key_matches和tag_value_matches的元素个数需要一致，且标签顺序需要完全匹配，不支持空字符串, 如：tag_key_matches=env&tag_key_matches=team。
    **约束限制**:
    支持批量查询多个标签，最多支持10个标签。
    **取值范围**：
    最小数量 1，最大数量 10
    **默认取值**:
    不涉及。
  --tag_match_policy
    optional    string    query    **参数解释**： 
    标签匹配模式，仅针对tag_key_exists，tag_key_matches，tag_value_matches参数生效。
    - ALL: 若请求中包含tag_key_exists参数，查询规则为资源标签需要包含tag_key_exists中的所有元素，若请求中tag_key_matches以及tag_value_matches参数存在，查询规则为资源标签需要包含所有tag_key_matches以及tag_value_matches参数中指定的key-value对应的标签。
    - ANY: 若请求中包含tag_key_exists参数，查询规则为资源标签需要包含tag_key_exists中的任意一个元素，若请求中tag_key_matches以及tag_value_matches参数存在，查询规则为资源标签需要包含tag_key_matches以及tag_value_matches参数中任意一个key-value对应的标签。
    **约束限制**:
    不涉及。
    **取值范围**：
    - ALL
    - ANY
    **默认取值**:
    ALL
  --tag_value_matches
    optional    string    query    **参数解释**： 
    需要匹配的包含该标签的资源，需要和tag_key_matches条件配合使用，tag_key_matches和tag_value_matches的元素个数需要一致，且标签顺序需要完全匹配，不支持空字符串, 如：tag_key_matches=env&tag_value_matches=prod。
    **约束限制**:
    支持批量查询多个标签，最多支持10个标签。
    **取值范围**：
    最小数量 1，最大数量 10
    **默认取值**:
    不涉及。
```

## 请求示例

1. 执行 `hcloud AgentArts ListCoreRuntimeEndpoints --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ListCoreRuntimeEndpoints --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "runtime_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "tag_key_exists": "value",
    "tag_key_matches": "value",
    "tag_match_policy": "value",
    "tag_value_matches": "value"
  }
}
```

```bash
hcloud AgentArts ListCoreRuntimeEndpoints --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总记录数。
  items.[N].runtime_id
    string    **参数解释**:
    运行时ID。
  items.[N].id
    string    **参数解释**:
    运行时访问方式ID。
  items.[N].name
    string    **参数解释**:
    运行时访问方式名称。
  items.[N].description
    string    **参数解释**:
    运行时访问方式描述。
  items.[N].created_at
    string    **参数解释**:
    创建时间。
  items.[N].updated_at
    string    **参数解释**:
    最后更新时间。
  items.[N].target_version_name
    string    **参数解释**:
    目标版本名称。
  items.[N].routing_config.version_weights.[N].version_name
    string    **参数解释**:
    版本名称。
  items.[N].routing_config.version_weights.[N].weight
    number    **参数解释**:
    流量权重比例 (0.0 - 1.0)。
  items.[N].tags.[N].key
    string    **参数解释**:
    标签键。
  items.[N].tags.[N].value
    string    **参数解释**:
    标签值。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "created_at": "string",
      "description": "string",
      "id": "string",
      "name": "string",
      "routing_config": {
        "version_weights": [
          {
            "version_name": "v1.0.0",
            "weight": 0
          }
        ]
      },
      "runtime_id": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "target_version_name": "string",
      "updated_at": "string"
    }
  ],
  "total": 100
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.03000400",
  "error_msg": "请求参数错误：name字段不能为空"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AgentArts.03000401",
  "error_msg": "认证令牌已过期，请重新登录"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "coded_authorization_message": "eyJlcnJvciI6ICJVbmF1dGhvcml6ZWQifQ==",
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "AgentArts.03000403",
  "error_msg": "无权访问该资源"
}
```
### 错误响应示例（HTTP 429）

```json
{
  "error_code": "AgentArts.03000429",
  "error_msg": "请求过于频繁，请稍后重试"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.03000500",
  "error_msg": "服务器内部错误，请稍后重试"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
