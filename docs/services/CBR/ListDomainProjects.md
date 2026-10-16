# ListDomainProjects

根据指定租户名称查询项目列表。

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`GET /v3/domain/{{domain_name}}/projects`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_name
    required    string    path    租户名称
```

## 请求示例

```bash
hcloud CBR ListDomainProjects --cli-profile=profileName --domain_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  projects.[N].project_id
    string    -
  projects.[N].project_name
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "projects": [
    {
      "project_id": "fe1431a61f4242dd87e548f8f42ec0b4",
      "project_name": "cn-north-7"
    },
    {
      "project_id": "bccd81411c254e6890fe88d2f2ce406b",
      "project_name": "cn-north-7-virtual"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
