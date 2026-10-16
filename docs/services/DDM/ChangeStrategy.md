# ChangeStrategy

修改切换路由策略

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/databases/{{db_name}}/migration/jobs/{{job_id}}/route-switch-strategy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --db_name
    required    string    path    逻辑库名称
  --instance_id
    required    string    path    DDM实例ID
  --job_id
    required    string    path    任务流id
  --instance_id
    optional    string    body    实例id。
  --is_open_api
    optional    boolean    body    是否openapi。
  --logic_db_name
    optional    string    body    逻辑库名称。
  --project_id
    optional    string    body    项目id。
  --switch_route_begin_time
    optional    string    body    自动切换路由开始时间。
  --switch_route_end_time
    optional    string    body    自动切换路由结束时间。
  --task_id
    optional    string    body    任务id。
```

## 请求示例

1. 执行 `hcloud DDM ChangeStrategy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM ChangeStrategy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "instance_id": "value",
    "is_open_api": true,
    "logic_db_name": "value",
    "project_id": "value",
    "switch_route_begin_time": "value",
    "switch_route_end_time": "value",
    "task_id": "value"
  },
  "path": {
    "db_name": "value",
    "instance_id": "value",
    "job_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDM ChangeStrategy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
