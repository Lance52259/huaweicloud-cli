# ListTaurusDbNodeProcesses

分页查询TaurusDB节点中的用户会话线程，对应于show processlist命令，返回结果不含内部会话线程。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/nodes/{{node_id}}/processes`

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
    
    **默认值**：
    
    en-us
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
    required    string    path    **参数解释**：
    
    节点ID，此参数是节点的唯一标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为no07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    
    查询记录数。
    
    **约束限制**：
    
    必须为整数，不能为负数。
    
    **取值范围**：
    
    1-100
    
    **默认取值**：
    
    100
  --offset
    optional    integer    query    **参数解释**：
    
    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询。
    
    **约束限制**：
    
    必须为整数，不能为负数。
    
    **取值范围**：
    
    ≥0
    
    **默认取值**：
    
    0
```

## 请求示例

1. 执行 `hcloud GaussDB ListTaurusDbNodeProcesses --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ListTaurusDbNodeProcesses --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "node_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud GaussDB ListTaurusDbNodeProcesses --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  processes.[N].id
    integer    **参数解释**：
    
    用户会话线程ID。
  processes.[N].user
    string    **参数解释**：
    
    启动用户会话线程的用户。
  processes.[N].host
    string    **参数解释**：
    
    发送请求的主机和端口。
  processes.[N].db
    string    **参数解释**：
    
    当前访问的数据库名。
  processes.[N].command
    string    **参数解释**：
    
    当前执行的命令。
  processes.[N].time
    integer    **参数解释**：
    
    用户会话线程处于当前状态的持续时间，单位为秒。
  processes.[N].state
    string    **参数解释**：
    
    正在执行的SQL语句的当前状态。
  processes.[N].info
    string    **参数解释**：
    
    额外信息，通常是正在执行的语句。
  total_count
    integer    **参数解释**：
    
    节点中的用户会话线程总数。
    
    **取值范围**：
    
    ≥0
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "processes": [
    {
      "command": "Query",
      "db": null,
      "host": "100.98.212.252:29285",
      "id": 2075425,
      "info": "select sleep(1000)",
      "state": "User sleep",
      "time": 103,
      "user": "root"
    },
    {
      "command": "Query",
      "db": null,
      "host": "100.98.212.252:29285",
      "id": 2075426,
      "info": "show processlist",
      "state": "User sleep",
      "time": 105,
      "user": "root"
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
