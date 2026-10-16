# ModifyNodePriority

修改节点故障倒换优先级。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/nodes/{{node_id}}/priority`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --instance_id
    required    string    path    实例ID。
  --node_id
    required    string    path    节点ID。
  --priority
    required    integer    body    故障倒换优先级。
    
    故障倒换优先级的取值范围为1~16以及-1。取正数时数字越小，优先级越大，即故障倒换时，主节点会优先倒换到优先级高的只读节点上，优先级相同的只读节点选为主节点的概率相同。取-1时表示节点不参与故障倒换，当单可用区实例超过两个只读节点，或者多可用区实例修改后的可用区多于1个时可以设置成-1。
```

## 请求示例

1. 执行 `hcloud GaussDB ModifyNodePriority --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ModifyNodePriority --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "priority": 1
  },
  "path": {
    "instance_id": "value",
    "node_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB ModifyNodePriority --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    工作流ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "b054f3e1-64f8-4219-ad48-f9ac494c6983"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
