# DescribeGroups

批量查询指定用户组详情。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenterStore（IdentityCenterStore）
- 接口版本：v1
- 请求方式：`POST /v1/identity-stores/{{identity_store_id}}/groups/batch-query`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --identity_store_id
    required    string    path    身份源的全局唯一标识符（ID）
  --group_ids.[N]
    required    array<string>    body    用户组唯一标识符（ID）列表
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IdentityCenterStore DescribeGroups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenterStore DescribeGroups --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "group_ids": [
      {}
    ]
  },
  "path": {
    "identity_store_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IdentityCenterStore DescribeGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  groups.[N].description
    string    包含组描述的字符串
  groups.[N].display_name
    string    包含组显示名称的字符串
  groups.[N].external_id
    string    外部身份源分配给此资源的标识符
  groups.[N].external_ids.[N].id
    string    外部身份提供商颁发给此资源的标识符
  groups.[N].external_ids.[N].issuer
    string    外部标识符的颁发者
  groups.[N].group_id
    string    身份源中IdentityCenter用户组的全局唯一标识符（ID）
  groups.[N].identity_store_id
    string    身份源的全局唯一标识符（ID）
  groups.[N].created_at
    integer    创建时的时间戳
  groups.[N].created_by
    string    创建者
  groups.[N].updated_at
    integer    更新时的时间戳
  groups.[N].updated_by
    string    更新者
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "created_at": 1753794050369,
    "created_by": "9ec6f4f5dd28485cbcdd9804c5428331",
    "description": "description",
    "display_name": "group test",
    "group_id": "749aa4a2-6774-4fbb-aefa-94c68cxxxx1",
    "identity_store_id": "d-a23adaxxxx",
    "updated_at": 1753794050369,
    "updated_by": "9ec6f4f5dd28485cbcdd9804c5428331"
  }
]
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
