# ShowSecretVersion

查询指定凭据版本的信息和版本中的明文凭据值，只能查询ENABLED状态的凭据。
通过/v1/{project_id}/secrets/{secret_name}/versions/latest （即将当前接口URL中的{version_id}赋值为latest）可访问凭据最新版本的凭据值。


- 云服务：CSMS（CSMS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/secrets/{{secret_name}}/versions/{{version_id}}`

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
```

## 请求示例

```bash
hcloud CSMS ShowSecretVersion --cli-profile=profileName --project_id=value --secret_name=value --version_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  version.version_metadata.id
    string    凭据的版本号标识符，凭据对象下唯一。
  version.version_metadata.create_time
    integer    凭据版本创建时间，时间戳，即从1970年1月1日至该时间的总秒数。
  version.version_metadata.expire_time
    integer    凭据版本过期时间，时间戳，即从1970年1月1日至该时间的总秒数。默认为空，凭据订阅“版本过期”事件类型时，有效期判断所依据的值。
  version.version_metadata.kms_key_id
    string    加密版本凭据值的KMS主密钥ID。
  version.version_metadata.secret_name
    string    凭据名称。
  version.version_metadata.version_stages.[N]
    array<string>    凭据版本在存入时需要被同时标记的版本状态。
  version.secret_binary
    string    二进制类型凭据在base64编码后的明文，凭据管理服务将其加密后，存入凭据的初始版本中。
    
    类型：base64编码的二进制数据对象。
  version.secret_string
    string    文本类型凭据的明文，凭据管理服务将其加密后，存入凭据的初始版本中。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "version": {
    "secret_string": "\\\"demo_key\\\":\\\"demo_value\\\"",
    "version_metadata": {
      "create_time": 1581507580000,
      "id": "v6",
      "kms_key_id": "b168fe00ff56492495a7d22974df2d0b",
      "secret_name": "secret-name-demo",
      "version_stages": [
        "SYSCURRENT"
      ]
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
