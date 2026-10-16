# ShowBackupRestoreTime

查询实例的可恢复时间段。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/restore-time`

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
    required    string    path    租户在某一project下的实例ID。
  --date
    optional    string    query    所需查询的日志，为yyyy-mm-dd字符串格式，时区为UTC。
  --end_time
    optional    string    query    **参数解释**：
    
    所需查询的结束时间戳。
    
    **约束限制**：
    
    - “end_time”有值时，“start_time”必选。
    - “date”有值时，“end_time”失效。
    
    **取值范围**：
    
    格式为UNIX时间戳，单位是毫秒，时区为UTC标准时区。传参时需要将对应时区的时间转为标准时区对应的时间戳，比如，北京时区的时间点需要-8h后再转为时间戳。
    
    **默认取值**：
    
    不涉及。
  --start_time
    optional    string    query    **参数解释**：
    
    所需查询的起始时间戳。
    
    **约束限制**：
    
    - “start_time”有值时，“end_time”必选。
    - “date”有值时，“start_time”失效。
    
    **取值范围**：
    
    格式为UNIX时间戳，单位是毫秒，时区为UTC标准时区。传参时需要将对应时区的时间转为标准时区对应的时间戳，比如，北京时区的时间点需要-8h后再转为时间戳。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDB ShowBackupRestoreTime --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowBackupRestoreTime --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "date": "value",
    "end_time": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud GaussDB ShowBackupRestoreTime --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  restore_times.[N].start_time
    integer    可恢复时间段的起始时间点，UNIX时间戳格式，单位是毫秒，时区是UTC。
  restore_times.[N].end_time
    integer    可恢复时间段的结束时间点，UNIX时间戳格式，单位是毫秒，时区是UTC。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "restore_times": [
    {
      "end_time": 1675094400000,
      "start_time": 1675149246000
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
