# RestoreInstance

恢复到当前实例。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/recovery`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --source.instance_id
    required    string    body    实例ID，可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
  --target.instance_id
    required    string    body    实例ID，可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
  --source.backup_id
    optional    string    body    用于恢复的备份ID。当使用备份文件恢复时需要指定该参数。
  --source.restore_time
    optional    string    body    恢复数据的时间点，格式为UNIX时间戳，单位是毫秒，时区为UTC。
  --source.type
    optional    string    body    表示恢复方式，枚举值：
    - “backup”，表示使用备份文件恢复，按照此方式恢复时，“type”字段为非必选，“backup_id”必选。
    - “timestamp”，表示按时间点恢复，按照此方式恢复时，“type”字段必选，“restore_time”必选。
```

## 请求示例

1. 执行 `hcloud DDS RestoreInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDS RestoreInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "source": {
      "backup_id": "value",
      "instance_id": "value",
      "restore_time": "value",
      "type": "value"
    },
    "target": {
      "instance_id": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DDS RestoreInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    恢复到当前实例的异步任务ID。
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
