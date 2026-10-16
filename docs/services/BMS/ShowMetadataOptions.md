# ShowMetadataOptions

查询云服务器元数据配置，通过本接口，您可以查询指裸金属服务器的元数据配置。

- 云服务：BMS（BMS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/baremetalservers/{{server_id}}/metadata-options`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    裸金属服务器ID。
```

## 请求示例

```bash
hcloud BMS ShowMetadataOptions --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  http_endpoint
    string    是否禁用IMDS服务。
  http_tokens
    string    是否要求携带token。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "http_endpoint": "enabled",
  "http_tokens": "required"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
