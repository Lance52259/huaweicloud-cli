# CreateSecretVersion

在指定的凭据中，创建一个新的凭据版本，用于加密保管新的凭据值。默认情况下，新创建的凭据版本被标记为SYSCURRENT状态，而SYSCURRENT标记的前一个凭据版本被标记为SYSPREVIOUS状态。您可以通过指定VersionStage参数来覆盖默认行为。

- 云服务：CSMS（CSMS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/secrets/{{secret_name}}/versions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --secret_name
    required    string    path    凭据名称。
  --expire_time
    optional    integer    body    凭据版本过期时间，时间戳，即从1970年1月1日至该时间的总秒数。默认为空，凭据订阅“版本过期”事件类型时，有效期判断所依据的值。
  --secret_binary
    optional    string    body    新创建凭据的凭据值，将其加密后，存入初始版本中。
    
    类型：base64编码的二进制数据对象。
    
    约束：secret_binary和secret_string必须且只能设置一个，最大32K。
  --secret_string
    optional    string    body    新创建凭据的凭据值，将其加密后，存入初始版本中。
    
    约束：secret_binary和 secret_string必须且只能设置一个，最大32K。
  --version_stages.[N]
    optional    array<string>    body    凭据版本在存入时需要被同时标记的版本状态。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CSMS CreateSecretVersion --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSMS CreateSecretVersion --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "expire_time": 1581507580000,
    "secret_binary": "this is a demo secret binary",
    "secret_string": "this is a demo secret string",
    "version_stages": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "secret_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CSMS CreateSecretVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
    "id": "v1",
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
