# ListSessionMemoryContext

查询数据库实例节点的会话内存上下文列表。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/session/memory-context`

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
  --limit
    required    integer    query    **参数解释**:
    查询记录数。例如该参数设定为10，则查询结果最多只显示10条记录。
    **约束限制**:
    不涉及。
    **取值范围**:
    [1, 100]
    **默认取值**:
    默认为100。
  --node_id
    required    string    query    **参数解释**:
    节点ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --offset
    required    integer    query    **参数解释**:
    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询。例如：该参数指定为0，limit指定为10，则只展示第1~10条数据。
    **约束限制**:
    不涉及。
    **取值范围**:
    [0, 2^31-1]
    **默认取值**:
    默认为0（偏移0条数据，表示从第一条数据开始查询）。
  --session_id
    required    string    query    **参数解释**:
    会话ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ListSessionMemoryContext --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListSessionMemoryContext --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "node_id": "value",
    "offset": 1,
    "session_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ListSessionMemoryContext --cli-profile=profileName --cli-jsonInput=request.json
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
  memory_context_info.[N].context_name
    string    **参数解释**:
    内存上下文名称。
    **取值范围**:
    不涉及。
  memory_context_info.[N].amount
    integer    **参数解释**:
    会话上下文数量。
    **取值范围**:
    大于等于0。
  memory_context_info.[N].size
    number    **参数解释**:
    会话上下文总大小。
    **取值范围**:
    大于等于0。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "memory_context_info": [
    {
      "amount": 1,
      "context_name": "AITopMemoryContext",
      "size": 2.45
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
