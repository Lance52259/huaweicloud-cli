# ShowHistoricalSqlFilterRule

查询历史SQL限流规则。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/sql-filter/history-rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：            
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    - en-us
    - zh-cn
    
    **默认取值**：
    
    en-us。
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --node_id
    required    string    query    **参数解释**：
    
    节点ID，此参数是节点的唯一标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，前面为UUID，后缀为no07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --sql_type
    optional    string    query    **参数解释**：
    
    SQL限流类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - SELECT：查询语句。
    - UPDATE：更新语句。
    - DELETE：删除语句。
    - INSERT：插入语句。
    
    **默认取值**：
    
    不传则默认查询所有类型的限流规则。
```

## 请求示例

1. 执行 `hcloud GaussDB ShowHistoricalSqlFilterRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowHistoricalSqlFilterRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "node_id": "value",
    "sql_type": "value"
  }
}
```

```bash
hcloud GaussDB ShowHistoricalSqlFilterRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  sql_filter_rules.[N].instance_id
    string    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  sql_filter_rules.[N].node_id
    string    **参数解释**：
    
    节点ID。
    
    **取值范围**：
    
    与入参中的节点ID一致。
    
    **默认取值**：
    
    不涉及。
  sql_filter_rules.[N].pattern
    string    **参数解释**：
    
    SQL限流规则。
    
    **取值范围**：
    
    由一个或多个关键字（最多为128个关键字）组成，关键字之间通过"~"分隔符分开，如select~from~t1。规则中不能包含‘\’、中英文逗号、‘~~’，不能以‘~’结尾。
    
    **默认取值**：
    
    不涉及
  sql_filter_rules.[N].sql_type
    string    **参数解释**：
    
    SQL限流类型。
    
    **取值范围**：
    
    - SELECT：查询语句。
    - UPDATE：更新语句。
    - DELETE：删除语句。
    - INSERT：插入语句。
    
    **默认取值**：
    
    不涉及。
  sql_filter_rules.[N].max_concurrency
    integer    **参数解释**：
    
    最大并发数。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  sql_filter_rules.[N].create_at
    integer    **参数解释**：
    
    SQL限流规则创建时间。
    
    **取值范围**：
    
    0 - 9223372036854775807。
    
    **默认取值**：
    
    不涉及
  sql_filter_rules.[N].expire_at
    integer    **参数解释**：
    
    SQL限流规则失效时间。
    
    **取值范围**：
    
    0 - 9223372036854775807。
    
    **默认取值**：
    
    不涉及
  sql_filter_rules.[N].delete_at
    integer    **参数解释**：
    
    SQL限流规则删除时间。
    
    **取值范围**：
    
    0 - 9223372036854775807。
    
    **默认取值**：
    
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "sql_filter_rules": [
    {
      "create_at": 1753254294,
      "delete_at": 1753254394,
      "expire_at": 1753254294,
      "instance_id": "af315b8e6aaa41799bd9a31f2de15abcin07",
      "max_concurrency": 0,
      "node_id": "c01a5645eb2c4fb6a9373542f5366e50no07",
      "pattern": "select~from~t1",
      "sql_type": "SELECT"
    },
    {
      "create_at": 1753254294,
      "delete_at": 1753254394,
      "expire_at": 1753254294,
      "instance_id": "af315b8e6aaa41799bd9a31f2de15abcin07",
      "max_concurrency": 1,
      "node_id": "c01a5645eb2c4fb6a9373542f5366e50no07",
      "pattern": "select~from~t2",
      "sql_type": "SELECT"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
