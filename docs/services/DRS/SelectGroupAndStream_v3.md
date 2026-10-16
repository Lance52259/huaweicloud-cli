# SelectGroupAndStream

查询任务的LTS配置。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/jobs/{{job_id}}/lts-log-switch`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --job_id
    required    string    path    任务ID。
```

## 请求示例

```bash
hcloud DRS SelectGroupAndStream/v3 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job.log_group_id
    string    日志组ID。
  job.log_stream_id
    string    日志流ID。
  job.lts_enabled
    boolean    是否开启LTS。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job": {
    "log_group_id": "dfc5d3ee-ca8d-44c6-81b0-28f6c843048b",
    "log_stream_id": "f6774c34-73c0-4808-902e-952d83f4804b",
    "lts_enabled": true
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
