# DeleteElasticCloudPhones

删除弹性云手机实例

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/elastic-cloud-phones`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ids.[N]
    required    array<string>    body    弹性云手机实例id列表
```

## 请求示例

1. 执行 `hcloud CPH DeleteElasticCloudPhones --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPH DeleteElasticCloudPhones --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CPH DeleteElasticCloudPhones --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  jobs.[N].elastic_cloud_phone_id
    string    弹性云手机实例的唯一标识ID，弹性云手机实例相关任务包含此字段。
  jobs.[N].job_id
    string    任务的唯一标识。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    "string"
  ],
  "request_id": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
