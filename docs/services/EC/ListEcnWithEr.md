# ListEcnWithEr

根据企业连接网络ID，查询企业连接网络网与企业路由器关联关系

- 云服务：EC（EC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/enterprise-connect/enterprise-connect-network/{{ecn_id}}/relationship/enterprise-router`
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
```

## 请求示例

```bash
hcloud EC ListEcnWithEr --cli-profile=profileName --domain_id=value --ecn_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ecn_er_relationships.[N].id
    string    企业连接网络关联企业路由器ID
  ecn_er_relationships.[N].er_id
    string    企业路由器ID
  ecn_er_relationships.[N].region_id
    string    区域ID
  ecn_er_relationships.[N].status
    string    状态
  ecn_er_relationships.[N].health_status
    string    健康状态
  ecn_er_relationships.[N].created_at
    string    创建时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ecn_er_relationships": [
    {
      "created_at": "2023-07-17T12:23:31.759Z",
      "er_id": "706d52fc-15ca-44f1-b0cc-1f1bc083f87e",
      "health_status": "normal",
      "id": "5ff424b7-f889-4969-bc8f-ff1ac5f70b9b",
      "region_id": "cn-southwest-242",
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
