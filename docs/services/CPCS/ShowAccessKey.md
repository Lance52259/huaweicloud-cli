# ShowAccessKey

下载访问密钥且只能下载一次。

- 云服务：CPCS（CPCS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/dew/cpcs/apps/{{app_id}}/access-keys/{{access_key_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --access_key_id
    required    string    path    访问密钥ID
  --app_id
    required    string    path    应用ID
```

## 请求示例

```bash
hcloud CPCS ShowAccessKey --cli-profile=profileName --project_id=value --access_key_id=value --app_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  access_key
    string    访问密钥的access key
  secret_key
    string    访问密钥的secret key
  app_id
    string    应用id
  key_name
    string    密钥名称
  is_imported
    boolean    是否导入
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_key": "string",
  "app_id": "string",
  "is_imported": false,
  "key_name": "string",
  "secret_key": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
