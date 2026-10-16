# SyncExternalUser

同步域控用户（组）。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v3/{{project_id}}/domains/sync-external-user`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --auth_config_id
    required    string    query    认证配置id。
  --domain_id
    required    string    query    域控id。
  --enterprise_id
    optional    string    query    待同步的用户归属的企业项目id。
```

## 请求示例

```bash
hcloud Workspace SyncExternalUser --cli-profile=profileName --project_id=value --auth_config_id=value --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    同步用户（组）的任务ID。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "c619693f-6954-4f85-875a-28b51d759f17"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
