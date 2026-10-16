# UpdateVersion

当前支持更新指定凭据版本的有效期，只能更新ENABLED状态的凭据。在关联订阅的事件包含“版本过期”基础事件类型时，每次更新版本有效期后仅会触发一次事件通知。

- 云服务：CSMS（CSMS）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/secrets/{{secret_name}}/versions/{{version_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --secret_name
    required    string    path    凭据名称。
  --version_id
    required    string    path    凭据的版本标识符。
  --expire_time
    required    integer    body    凭据版本过期时间，时间戳，即从1970年1月1日至该时间的总秒数。默认为空，凭据订阅“版本过期”事件类型时，有效期判断所依据的值。
```

## 请求示例

```bash
hcloud CSMS UpdateVersion --cli-profile=profileName --project_id=value --secret_name=value --version_id=value --expire_time=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  version_metadata.id
    string    凭据的版本号标识符，凭据对象下唯一。
  version_metadata.create_time
    integer    凭据版本创建时间，时间戳，即从1970年1月1日至该时间的总秒数。
  version_metadata.expire_time
    integer    凭据版本过期时间，时间戳，即从1970年1月1日至该时间的总秒数。默认为空，凭据订阅“版本过期”事件类型时，有效期判断所依据的值。
  version_metadata.kms_key_id
    string    加密版本凭据值的KMS主密钥ID。
  version_metadata.secret_name
    string    凭据名称。
  version_metadata.version_stages.[N]
    array<string>    凭据版本在存入时需要被同时标记的版本状态。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "version_metadata": {
    "create_time": 1581507580000,
    "id": "v3",
    "kms_key_id": "b168fe00ff56492495a7d22974df2d0b",
    "secret_name": "secret-name-demo",
    "version_stages": [
      "SYSCURRENT"
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
