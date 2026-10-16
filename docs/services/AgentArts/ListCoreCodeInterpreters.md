# ListCoreCodeInterpreters

该API用于查询代码解释器列表。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/core/code-interpreters`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    **参数解释：**
    限制数量。
    **约束限制：**
    不涉及。
    **取值范围：**
    正整数，最大值100。
    **默认取值：**
    100。
  --name
    optional    string    query    **参数解释：**
    按代码解释器名称过滤。
    **约束范围：**
    不涉及
    **取值范围：**
    长度在2到40之间
    **默认取值：**
    空
  --offset
    optional    integer    query    **参数解释：**
    返回结果偏移量。
    **约束限制：**
    必须为非负整数。
    **取值范围：**
    0-100000。
    **默认取值：**
    0。
  --sort_dir
    optional    string    query    **参数解释：**
    排序方向
    **约束范围：**
    不涉及
    **取值范围：**
    必须是asc或desc
    **默认取值：**
    缺省值为desc
  --sort_key
    optional    string    query    **参数解释：**
    排序字段
    **约束范围：**
    不涉及
    **取值范围：**
    必须是created_at或updated_at
    **默认取值：**
    缺省值为created_at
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
    支持批量查询多个标签，最多支持10个标签。tag_key_matches和tag_value_matches键值对不可重复.
    **取值范围**：
    最小数量 1，最大数量 10
    **默认取值**:
    不涉及。
  --tag_match_policy
    optional    string    query    **参数解释**:
    标签匹配模式，仅针对tag_key_exists，tag_key_matches，tag_value_matches参数生效。
    - ALL: 若请求中包含tag_key_exists参数，查询规则为资源标签需要包含tag_key_exists中的所有元素，若请求中tag_key_matches以及tag_value_matches参数存在，查询规则为资源标签需要包含所有tag_key_matches以及tag_value_matches参数中指定的key-value对应的标签。
    三个参数都存在时，取tag_key_exists和tag_key_matches，tag_value_matches的交集 
    - ANY: 若请求中包含tag_key_exists参数，查询规则为资源标签需要包含tag_key_exists中的任意一个元素，若请求中tag_key_matches以及tag_value_matches参数存在，查询规则为资源标签需要包含tag_key_matches以及tag_value_matches参数中任意一个key-value对应的标签。
    三个参数都存在时，取tag_key_exists和tag_key_matches，tag_value_matches的并集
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
    需要匹配的包含该标签的资源，需要和tag_key_matches条件配合使用，tag_key_matches和tag_value_matches的元素个数需要一致，且标签顺序需要完全匹配，支持空字符串,  如：tag_key_matches=env&tag_value_matches=prod。
    **约束限制**:
    支持批量查询多个标签，最多支持10个标签。tag_key_matches和tag_value_matches键值对不可重复.
    **取值范围**：
    最小数量 1，最大数量 10
    **默认取值**:
    不涉及。
```

## 请求示例

1. 执行 `hcloud AgentArts ListCoreCodeInterpreters --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ListCoreCodeInterpreters --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "tag_key_exists": "value",
    "tag_key_matches": "value",
    "tag_match_policy": "value",
    "tag_value_matches": "value"
  }
}
```

```bash
hcloud AgentArts ListCoreCodeInterpreters --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    **参数解释：**
    总记录数。
    **取值范围：**
    正整数。
  items.[N].id
    string    **参数解释：**
    工具ID。
    **取值范围：**
    符合UUID规则^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$的36位字符串。
  items.[N].name
    string    **参数解释：**
    工具的名称。
    **取值范围：**
    符合正则^[a-z][a-z0-9-]{0,38}[a-z0-9]$，即必须以小写字母开头，小写字母或数字结尾，中间可包含数字、小写字母、中划线，字符长度必须在2-40个字符之间。
  items.[N].description
    string    **参数解释：**
    工具的描述。
    **取值范围：**
    任意字符，长度不能超过4096个字符
  items.[N].created_at
    string    **参数解释：**
    创建时间。
    **取值范围：**
    ISO 8601格式的时间字符串，例如：2026-04-09T08:29:59.922+00:00。
  items.[N].updated_at
    string    **参数解释：**
    更新时间。
    **取值范围：**
    ISO 8601格式的时间字符串，例如：2026-04-09T08:29:59.922+00:00。
  items.[N].execution_agency_name
    string    **参数解释：**
    为工具提供访问云服务的权限的IAM委托名。
    **取值范围：**
    IAM委托名长度必须在1-64个字符之间，字符规则以IAM服务校验规则为准。
  items.[N].agent_gateway_id
    string    **参数解释：**
    工具入口的AgentGateway的ID。
    **取值范围：**
    符合UUID规则 ^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$的36位字符串。
  items.[N].workload_identity.urn
    string    工作负载身份的URN。
  items.[N].access_endpoint
    string    **参数解释：**
    访问域名。
    **取值范围：**
    不涉及。
  items.[N].observability.logs.enabled
    boolean    **参数解释：**
    是否开启日志采集。
    - 未开启，工具运行过程产生的日志无法上报至云日志服务(LTS)。
    - 开启后，工具运行过程产生的日志会上报至云日志服务(LTS)。
    
    **约束限制：**
    不涉及。
    **取值范围：**
    - true打开。
    - false关闭。
    
    **默认取值：**
    false。
  items.[N].observability.logs.group_id
    string    **参数解释：**
    工具的日志组ID。
    **约束限制：**
    当前不支持更新、指定。
    **取值范围：**
    长度不能超过64个字符。
    **默认取值：**
    不涉及。
  items.[N].observability.logs.stream_id
    string    **参数解释：**
    工具的日志流ID。
    **约束限制：**
    当前不支持更新、指定。
    **取值范围：**
    长度不能超过64个字符。
    **默认取值：**
    不涉及。
  items.[N].observability.metrics.enabled
    boolean    **参数解释：**
    是否开启自定义指标采集。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true 开启。
    - false 关闭。
    **默认取值：**
    false。
  items.[N].observability.metrics.instance_id
    string    **参数解释：**
    自定义指标实例ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度不能超过64个字符。
    **默认取值：**
    不涉及。
  items.[N].observability.tracing.enabled
    boolean    **参数解释：**
    是否开启调用链采集。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true 开启。
    - false 关闭。
    **默认取值：**
    false。
  items.[N].observability.tracing.service_group
    string    **参数解释：**
    调用链服务组名。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度不能超过64个字符。
    **默认取值：**
    不涉及。
  items.[N].tags.[N].key
    string    **参数解释：**
    标签键。
    **约束限制：**
    不能为空，且单个资源标签键不能重复。
    **取值范围：**
    符合规则^((?!\s)(?!_sys_)[\p{L}\p{Z}\p{N}_.:\/=+\-@]*)(?<!\s)$，即可以包含任意语种的字母、数字和空格，以及_.:=+-@字符，但首尾不能包含空格，且不能以_sys_开头，且长度在1到128之间。
    **默认取值：**
    不涉及。
  items.[N].tags.[N].value
    string    **参数解释：**
    标签值。
    **约束限制：**
    不涉及。
    **取值范围：**
    符合规则^([\p{L}\p{Z}\p{N}_.:\/=+\-@]*)$，即可以包含任意语种的字母、数字和空格，以及_.:/=+-@字符，且长度不能超过255个字符。
    **默认取值：**
    不涉及
  items.[N].status
    string    **参数解释：**
    工具状态。
    **取值范围：**
    - RUNNING：运行中。
    - DELETING：删除中。
    - DELETE_FAILED：删除失败。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "agent_gateway_id": "a1b2c3d4-xxxx-xxxx-abcd-ef1234567890",
      "created_at": "2026-03-14T11:08:50.244+00:00",
      "description": "zxvbzxb",
      "id": "386ab51c-aaa0-xxxx-xxxx-60243a1e22fa",
      "name": "asfasfasf",
      "observability": {
        "logs": {
          "enabled": false
        }
      },
      "tags": [
        {
          "key": "bbbbbbb",
          "value": "zzzzzzzz"
        }
      ],
      "updated_at": "2026-03-14T11:08:50.244+00:00",
      "workload_identity": {
        "urn": "urn_demo"
      }
    }
  ],
  "total_count": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.04000400",
  "error_msg": "Invalid parameter."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AgentArts.04000401",
  "error_msg": "Authentication failed: invalid token."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": {
    "error_code": "XXX",
    "error_msg": "XXXX"
  },
  "encoded_authorization_message": "eyJlcnJvciI6ICJVbmF1dGhvcml6ZWQifQ==",
  "error_code": "AgentArts.04000403",
  "error_msg": "Authentication failed: you have no permission of XXX"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AgentArts.04000404",
  "error_msg": "resource xxx not exist"
}
```
### 错误响应示例（HTTP 429）

```json
{
  "error_code": "AgentArts.04000429",
  "error_msg": "The interface has been limited."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.04000500",
  "error_msg": "Internal error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
