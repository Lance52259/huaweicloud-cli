# BatchGetSecretValue

批量查询明文凭据值，仅获取latest凭据值，即仅获取凭据版本状态为"SYSCURRENT"的凭据版本值。

- 云服务：CSMS（CSMS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/secrets/batch-get-secret-value`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --secret_name_list.[N]
    optional    array<string>    body    **参数解释：** 
    待获取凭据值的凭据名称。
    **约束限制：** 
    不涉及 
    **取值范围：**
    不涉及 
    **默认取值：** 
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CSMS BatchGetSecretValue --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSMS BatchGetSecretValue --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "secret_name_list": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CSMS BatchGetSecretValue --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    **参数解释：** 
    返回的凭据版本总数
    **取值范围：**
    不涉及
  versions.[N].version_metadata.id
    string    凭据的版本号标识符，凭据对象下唯一。
  versions.[N].version_metadata.create_time
    integer    凭据版本创建时间，时间戳，即从1970年1月1日至该时间的总秒数。
  versions.[N].version_metadata.expire_time
    integer    凭据版本过期时间，时间戳，即从1970年1月1日至该时间的总秒数。默认为空，凭据订阅“版本过期”事件类型时，有效期判断所依据的值。
  versions.[N].version_metadata.kms_key_id
    string    加密版本凭据值的KMS主密钥ID。
  versions.[N].version_metadata.secret_name
    string    凭据名称。
  versions.[N].version_metadata.version_stages.[N]
    array<string>    凭据版本在存入时需要被同时标记的版本状态。
  versions.[N].secret_binary
    string    二进制类型凭据在base64编码后的明文，凭据管理服务将其加密后，存入凭据的初始版本中。
    
    类型：base64编码的二进制数据对象。
  versions.[N].secret_string
    string    文本类型凭据的明文，凭据管理服务将其加密后，存入凭据的初始版本中。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total_count": 2,
  "versions": [
    {
      "secret_string": "{\"AA\":\"AA\"}",
      "version_metadata": {
        "create_time": 1786671025000,
        "expire_time": null,
        "id": "v5",
        "kms_key_id": "6452d410-dbb7-4700-9c10-9ff1d470e132",
        "secret_name": "001123",
        "version_stages": [
          "SYSCURRENT"
        ]
      }
    },
    {
      "secret_string": "{\"AA2\":\"AA\"}",
      "version_metadata": {
        "create_time": 1786671025000,
        "expire_time": null,
        "id": "v2",
        "kms_key_id": "6452d410-dbb7-4700-9c10-9ff1d470e132",
        "secret_name": "001123",
        "version_stages": [
          "SYSCURRENT"
        ]
      }
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
