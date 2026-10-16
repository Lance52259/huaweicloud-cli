# OfflineNodes

当底层故障导致节点无法正常工作时，可以对该节点执行关机操作，关机后会由其他节点接管业务。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/nodes`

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
    required    string    body    操作类型 ,shutdown代表关机,开机是startup。
  --node_ids.[N]
    required    array<string>    body    节点ID列表,最多10个。
```

## 请求示例

1. 执行 `hcloud GaussDBforNoSQL OfflineNodes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL OfflineNodes --skeleton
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
hcloud GaussDBforNoSQL OfflineNodes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    工作流ID。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "e20eae83-1e77-4d58-8d92-c195e6372b0b"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
