# ChangeStrategy

修改切换路由策略

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/databases/{{db_name}}/migration/jobs/{{job_id}}/route-switch-strategy`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DDM ChangeStrategy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM ChangeStrategy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "instance_id": "string",
    "is_open_api": true,
    "logic_db_name": "string",
    "project_id": "string",
    "switch_route_begin_time": "string",
    "switch_route_end_time": "string",
    "task_id": "string"
  },
  "path": {
    "db_name": "value",
    "instance_id": "value",
    "job_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DDM ChangeStrategy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
