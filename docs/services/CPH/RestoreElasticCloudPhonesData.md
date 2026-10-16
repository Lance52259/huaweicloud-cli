# RestoreElasticCloudPhonesData

批量恢复弹性云手机数据。同一个数据盘不能同时进行备份和恢复操作，否则会导致恢复任务执行失败。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/elastic-cloud-phones/restore`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --restore_info.backup_id
    required    string    body    数据盘备份ID。从CBR服务获取，格式为36位UUID。
  --restore_info.ids.[N]
    required    array<string>    body    弹性云手机ID集合。
```

## 请求示例

1. 执行 `hcloud CPH RestoreElasticCloudPhonesData --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPH RestoreElasticCloudPhonesData --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "restore_info": {
      "backup_id": "value",
      "ids": [
        {}
      ]
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CPH RestoreElasticCloudPhonesData --cli-profile=profileName --cli-jsonInput=request.json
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
    {
      "elastic_cloud_phone_id": "711fff90-5546-4d6b-b183-43323db23558",
      "job_id": "c34ac43ca3ed49748fca0f16b29bc863"
    }
  ],
  "request_id": "d78c48baf1f847c59dc53df47cd96964"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CPS.2062",
  "error_msg": "Parameter: backup_id is invalid, the backup resource type is invalid.",
  "request_id": "dd1e359fb6184c7a9230009b70e956c1"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
