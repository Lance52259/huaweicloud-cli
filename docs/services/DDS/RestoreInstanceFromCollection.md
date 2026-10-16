# RestoreInstanceFromCollection

库表级时间点恢复。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/restore/collections`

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
    required    string    path    实例ID，可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
  --restore_collections.[N].database
    required    string    body    数据库名称。
  --restore_collections.[N].collections.[N].new_name
    optional    string    body    恢复后表名。
  --restore_collections.[N].collections.[N].old_name
    optional    string    body    恢复前表名。
  --restore_collections.[N].collections.[N].restore_collection_time
    optional    string    body    数据库集合恢复时间点。UNIX时间戳格式，单位是毫秒，时区是UTC。
  --restore_collections.[N].restore_database_time
    optional    string    body    数据库恢复时间点。如果是数据库级恢复，该参数必传，UNIX时间戳格式，单位是毫秒，时区是UTC。
```

## 请求示例

1. 执行 `hcloud DDS RestoreInstanceFromCollection --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDS RestoreInstanceFromCollection --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "restore_collections": [
      {
        "collections": [
          {
            "new_name": "value",
            "old_name": "value",
            "restore_collection_time": "value"
          }
        ],
        "database": "value",
        "restore_database_time": "value"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDS RestoreInstanceFromCollection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    库表级恢复的异步任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "f85104b5-4a9c-4e0f-9505-fc5409d8f7ae"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
