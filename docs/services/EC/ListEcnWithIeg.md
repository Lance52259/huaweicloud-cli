# ListEcnWithIeg

根据企业连接网络ID，查询企业连接网络与智能企业网关绑定关系

- 云服务：EC（EC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/enterprise-connect/enterprise-connect-network/{{ecn_id}}/relationship/intelligent-enterprise-gateway`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    租户账号ID
  --ecn_id
    required    string    path    企业连接网络ID
  --ieg_id
    optional    string    query    智能企业网关ID
```

## 请求示例

```bash
hcloud EC ListEcnWithIeg --cli-profile=profileName --domain_id=value --ecn_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ecn_ieg_relationships.[N].id
    string    企业连接网络绑定智能企业网关ID
  ecn_ieg_relationships.[N].ieg_id
    string    智能企业网关ID
  ecn_ieg_relationships.[N].region_id
    string    区域ID
  ecn_ieg_relationships.[N].status
    string    状态
  ecn_ieg_relationships.[N].health_status
    string    健康状态
  ecn_ieg_relationships.[N].created_at
    string    创建时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ecn_ieg_relationships": [
    {
      "created_at": "2023-07-10T03:16:46.863Z",
      "health_status": "fault",
      "id": "6526ef25-ee91-4dab-869d-9c75a6c866c0",
      "ieg_id": "fc5deecf-2057-42da-875b-351108cbd912",
      "region_id": "cn-north-4",
      "status": "BIND_SUCCESS"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
