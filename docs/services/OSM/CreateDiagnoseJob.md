# CreateDiagnoseJob

开始一键诊断

- 云服务：OSM（OSM）
- 接口版本：v2
- 请求方式：`POST /v2.0/servicerequest/diagnose/job/start`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --type
    required    integer    body    任务类型，例如 ecs诊断任务 1，rds诊断任务 2
  --params.{*}
    optional    string    body    类型对应的特有参数，例如ecs需要传eip,rds 需要传输instanceId
  --region_id
    optional    string    body    节点id
```

## 请求示例

```bash
hcloud OSM CreateDiagnoseJob --cli-profile=profileName --type=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    错误码
  error_msg
    string    错误描述
  job_id
    string    工具任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "job_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
