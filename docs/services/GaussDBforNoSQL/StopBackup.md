# StopBackup

支持紧急情况下停止备份功能。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/backups/{{backup_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --backup_id
    required    string    path    备份ID。
  --action
    required    string    body    操作。stop代表停止。
```

## 请求示例

```bash
hcloud GaussDBforNoSQL StopBackup --cli-profile=profileName --project_id=value --backup_id=value --action=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    任务流ID。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
"{\n  \"job_id\":\"b52cc59d-e1e2-4e63-bb00-7694e126f66a\"\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
