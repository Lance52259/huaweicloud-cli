# ShowLogsExportStatus

查询日志采集状态及进度。

- 云服务：CloudDC（CloudDC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/physicalservers/{{id}}/logs/exports/{{export_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --export_id
    required    string    path    日志导出id
  --id
    required    string    path    imetal server id
```

## 请求示例

```bash
hcloud CloudDC ShowLogsExportStatus --cli-profile=profileName --project_id=value --export_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  export_id
    string    export task id
  status
    string    导出进度
  percentage
    string    导出进度百分比，范围0-100，如"10%"
  created_at
    string    导出开始时间，时间戳格式为ISO 8601，例如：2025-03-20T02:48:06+00:00
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "string",
  "export_id": "string",
  "percentage": "string",
  "status": "processing"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
