# ListCoreSpaces

查询租户下的所有记忆库信息，支持分页查询。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/core/spaces`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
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
    查询游标，即偏移量（条），用于分页查询时指定起始位置，从0开始。
    **约束限制：**
    不涉及。
    **取值范围：**
    0-100000。
    **默认取值：**
    0。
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
    长度为1-3个字符。允许的值为：
    - ALL
    - ANY
    **默认取值**:
    ALL
  --tag_value_matches
    optional    string    query    **参数解释**： 
    需要匹配的包含该标签的资源，需要和tag_key_matches条件配合使用，tag_key_matches和tag_value_matches的元素个数需要一致，且标签顺序需要完全匹配，不支持空字符串,  如：tag_key_matches=env&tag_value_matches=prod。
    **约束限制**:
    支持批量查询多个标签，最多支持10个标签。
    **取值范围**：
    最小数量 1，最大数量 10
    **默认取值**:
    不涉及。
```

## 请求示例

1. 执行 `hcloud AgentArts ListCoreSpaces --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ListCoreSpaces --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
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
hcloud AgentArts ListCoreSpaces --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  spaces.[N].id
    string    **参数解释：**
    记忆库 ID，唯一标识一个记忆库，可通过"创建Space"接口获取。
    **取值范围：**
    不涉及。
  spaces.[N].name
    string    **参数解释：**
    Space 名称。
    **取值范围：**
    不涉及。
  spaces.[N].description
    string    **参数解释：**
    Space 描述。
    **取值范围：**
    不涉及。
  spaces.[N].status
    string    **参数解释：**
    记忆库状态。
    **取值范围：**
    - creating: 创建中
    - running: 运行中
    - deleted: 已删除
    - create_failed: 创建失败
  spaces.[N].memory_strategy_count
    integer    **参数解释：**
    关联的记忆策略数目（个）。
    **取值范围：**
    不涉及。
  spaces.[N].message_ttl_days
    integer    **参数解释：**
    短期记忆过期时间（天），由 message_ttl_hours 换算。
    **取值范围：**
    不涉及。
  spaces.[N].tags.[N].key
    string    **参数解释：**
    标签key。
    **取值范围：**
    不涉及。
  spaces.[N].tags.[N].value
    string    **参数解释：**
    标签value。
    **取值范围：**
    不涉及。
  spaces.[N].created_at
    string    **参数解释：**
    记录的创建时间，由系统自动生成，格式为 ISO 8601（YYYY-MM-DDTHH:mm:ssZ）。
    **取值范围：**
    不涉及。
  spaces.[N].updated_at
    string    **参数解释：**
    记录的最近更新时间，由系统自动更新，格式为 ISO 8601（YYYY-MM-DDTHH:mm:ssZ）。
    **取值范围：**
    不涉及。
  size
    integer    **参数解释：**
    返回的记忆库数量（个）。
    **取值范围：**
    0-100。
    **取值范围：**
    不涉及。
  total
    integer    **参数解释：**
    记忆库总数（个）。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "size": 0,
  "spaces": [
    {
      "created_at": "string",
      "description": "string",
      "id": "string",
      "memory_strategy_count": 0,
      "message_ttl_days": 0,
      "name": "string",
      "status": "creating",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "updated_at": "string"
    }
  ],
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
