# CancelConnectionProcess

Kill进程

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/connections/{{connection_id}}/instance/kill-process`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connection_id
    required    string    path    连接ID
  --process_ids.[N]
    required    array<string>    body    查杀会话的ID列表
  --kill_all
    optional    boolean    body    是否查杀全部会话
  --node_id
    optional    string    body    实例节点ID，实例节点的唯一标识
  --node_role
    optional    string    body    实例节点类型（master：主节点，slave：副节点，readreplica：只读节点）
```

## 请求示例

1. 执行 `hcloud DAS CancelConnectionProcess --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS CancelConnectionProcess --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "kill_all": true,
    "node_id": "value",
    "node_role": "value",
    "process_ids": [
      {}
    ]
  },
  "path": {
    "connection_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS CancelConnectionProcess --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    查杀的会话的数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
