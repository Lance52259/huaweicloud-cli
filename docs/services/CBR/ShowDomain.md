# ShowDomain

由控制台调用的内部接口，用于仅在查询共享备份时获取源项目ID的域名信息。

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`GET /v3/domain/{{source_project_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --source_project_id
    required    string    path    源项目ID
```

## 请求示例

```bash
hcloud CBR ShowDomain --cli-profile=profileName --source_project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  project_name
    string    -
  project_id
    string    -
  domain_id
    string    -
  domain_name
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "domain_id": "domain_id",
  "domain_name": "domain_name",
  "project_id": "fe1431a61f4242dd87e548f8f42ec0b4",
  "project_name": "cn-north-7"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
