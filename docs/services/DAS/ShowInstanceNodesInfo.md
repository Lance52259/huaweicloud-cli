# ShowInstanceNodesInfo

获取实例节点信息

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instance/get-instance-nodes-info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --all_nodes
    optional    string    query    -
  --engine_type
    optional    string    query    数据库引擎类型
  --instance_id
    optional    string    query    实例ID
  --show_hidden_nodes
    optional    string    query    -
```

## 请求示例

1. 执行 `hcloud DAS ShowInstanceNodesInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ShowInstanceNodesInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "all_nodes": "value",
    "engine_type": "value",
    "instance_id": "value",
    "show_hidden_nodes": "value"
  }
}
```

```bash
hcloud DAS ShowInstanceNodesInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_id
    string    实例ID
  instance_name
    string    实例名称
  nodes.[N].id
    string    节点ID
  nodes.[N].name
    string    节点名
  nodes.[N].role
    string    节点角色
  nodes.[N].status
    string    节点状态
  nodes.[N].type
    string    节点类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
