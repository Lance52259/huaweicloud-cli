# UpdateSlavePriority

设置副本优先级，主节点故障时，权重越小的备节点切换为主节点的优先级越高。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/groups/{{group_id}}/replications/{{node_id}}/slave-priority`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_id
    required    string    path    分片ID。
  --instance_id
    required    string    path    实例ID。
  --node_id
    required    string    path    节点ID。
  --slave_priority_weight
    required    integer    body    副本优先级，取值范围是0到100，0为默认禁止倒换。
```

## 请求示例

1. 执行 `hcloud DCS UpdateSlavePriority --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS UpdateSlavePriority --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "slave_priority_weight": 1
  },
  "path": {
    "group_id": "value",
    "instance_id": "value",
    "node_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DCS UpdateSlavePriority --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
