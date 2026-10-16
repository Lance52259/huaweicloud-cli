# BatchDeleteListeners

批量删除监听器。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/elb/listeners/batch-delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --listener_ids.[N]
    required    array<string>    body    **参数解释**：待删除的监听器id列表。
    **约束限制**：一次最多删除10个监听器。
    **取值范围**：不涉及
    **默认取值**：不涉及
```

## 请求示例

1. 执行 `hcloud ELB BatchDeleteListeners/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB BatchDeleteListeners/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "listener_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ELB BatchDeleteListeners/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    批量删除任务id
  listener_ids.[N]
    array<string>    待删除的监听器id列表。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "6b76f5cb-cab8-48e2-919a-0ff55d230051",
  "listener_ids": [
    "5b2513ca-3290-46ad-b723-e47afb83b4d2",
    "c2d6bfd6-4eae-4995-8e5d-711fa592744c"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
