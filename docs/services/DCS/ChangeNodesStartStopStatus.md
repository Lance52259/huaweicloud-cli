# ChangeNodesStartStopStatus

实例节点启停。执行节点关机操作前的24小时内，需要对实例（单机实例除外）进行数据备份。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/instances/{{instance_id}}/nodes/status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --action
    optional    string    body    对实例节点的操作：
    
    start：开启节点
    
    stop：关闭节点
  --node_ids.[N]
    optional    array<string>    body    实例需要启停的节点ID列表。未配置该参数时，默认启停实例全部节点。
```

## 请求示例

1. 执行 `hcloud DCS ChangeNodesStartStopStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS ChangeNodesStartStopStatus --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "node_ids": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DCS ChangeNodesStartStopStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "8abfa7aa88ad5aa50188aef7ec0936d1"
}
```
### 错误响应示例（HTTP 405）

```json
{
  "error_code": "DCS.2001",
  "error_msg": "the latest backup records over 24h old, need to create new backup file."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
