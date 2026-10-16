# CreateLogDumpObs

该接口用于将指定的一个或多个日志流的日志转储到OBS服务。

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/log-dump/obs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --log_group_id
    required    string    body    日志组id。
  --log_stream_ids.[N]
    required    array<string>    body    日志流id列表, 可以指定一个或多个日志流进行obs周期性转储
  --obs_bucket_name
    required    string    body    obs 桶名称。
  --period
    required    integer    body    转储周期的长度， 与 period_unit 拼接后必须在该列表中 ["2min","5min","30min","1hour","3hour","6hour","12hour"]。
  --period_unit
    required    string    body    转储周期的单位， 与 period 拼接后必须在该列表中 ["2min","5min","30min","1hour","3hour","6hour","12hour"]。
  --storage_format
    required    string    body    转储格式 RAW/JSON， 默认为 RAW。
  --type
    required    string    body    周期性转储, 必须填 cycle。
  --dir_prefix_name
    optional    string    body    自定义文件夹路径。
  --prefix_name
    optional    string    body    转储至OBS桶中的日志文件前缀。
  --switch_on
    optional    boolean    body    是否开启转储 true/false, 默认为 true
```

## 请求示例

1. 执行 `hcloud LTS CreateLogDumpObs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS CreateLogDumpObs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "dir_prefix_name": "value",
    "log_group_id": "value",
    "log_stream_ids": [
      {}
    ],
    "obs_bucket_name": "value",
    "period": 1,
    "period_unit": "value",
    "prefix_name": "value",
    "storage_format": "value",
    "switch_on": true,
    "type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud LTS CreateLogDumpObs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  log_dump_obs_id
    string    转储id。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "log_dump_obs_id": "45fdc36b-xxxx-4567-xxxx-559xxxxdf968"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LTS.0009",
  "error_msg": "Failed to validate the request body"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "LTS.0414",
  "error_msg": "Invalid token"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "LTS.0001",
  "error_msg": "Invalid projectId"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "LTS.0202",
  "error_msg": "Failed to query lts struct log"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
