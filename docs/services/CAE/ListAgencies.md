# ListAgencies

获取委托列表。

- 云服务：CAE（CAE）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cae/agencies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud CAE ListAgencies --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  api_version
    string    API版本，固定值“v1”，该值不可修改。
  kind
    string    API类型，固定值“Agency”，该值不可修改。
  agencies.[N].name
    string    委托名称，固定值“cae_trust”，该值不可修改。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"api_version\": \"v1\",\n  \"kind\": \"Agency\",\n  \"agencies\": [\n    {\n      \"name\": \"cae_trust\",\n      \"roles\": [\"AOM FullAccess\", \"VPC FullAccess\"],\n      \"missing_roles\": [\"ELB FullAccess\"]\n    }\n  ]\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
