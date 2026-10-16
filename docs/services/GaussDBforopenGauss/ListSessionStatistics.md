# ListSessionStatistics

查询数据库实例节点的实时会话统计信息。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/session-statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
      - zh-cn
      - en-us
    
    **默认取值**:
    en-us
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --dimension
    required    string    query    **参数解释**
     统计维度。
    **约束限制**:
    不涉及。
    **取值范围**
    - usename：用户名。
    - client_addr：访问来源。
    - datname：数据库名。
    
    **默认取值**:
    不涉及。
  --limit
    optional    integer    query    **参数解释**
    查询记录数。
    **约束限制**:
    不涉及。
    **取值范围**
    [1, 100]
    **默认取值**
    默认为100。
  --offset
    optional    integer    query    **参数解释**
    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询。
    **约束限制**:
    不涉及。
    **取值范围**
    [0, 2^31-1]
    **默认取值**
    默认为0（偏移0条数据，表示从第一条数据开始查询）。
  --order
    optional    string    query    **参数解释**
    实时会话统计排序方式。
    **约束限制**:
    不涉及。
    **取值范围**
    - ASC：根据order_field值升序。
    - DESC：根据order_field值降序。
    
    **默认取值**
    ASC
  --order_field
    optional    string    query    **参数解释**
    实时会话统计排序字段。
    **约束限制**:
    不涉及。
    **取值范围**
    - active_num：活跃会话数。
    - total_num：总会话数。
    
    **默认取值**:
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ListSessionStatistics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListSessionStatistics --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "dimension": "value",
    "limit": 1,
    "offset": 1,
    "order": "value",
    "order_field": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ListSessionStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释**:
    总数。
    **取值范围**:
    不涉及。
  statistics_list.[N].name
    string    **参数解释**:
    统计数据名称。
    **取值范围**:
    不涉及。
  statistics_list.[N].active_num
    string    **参数解释**:
    活跃会话数。
    **取值范围**:
    不涉及。
  statistics_list.[N].total_num
    string    **参数解释**:
    总会话数。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "statistics": [
    {
      "active_num": "50",
      "name": "root",
      "total_num": "100"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
