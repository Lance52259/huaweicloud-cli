# ListEcnWithVpc

根据企业连接网络ID，查询企业连接网络与虚拟私有云关联关系

- 云服务：EC（EC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/enterprise-connect/enterprise-connect-network/{{ecn_id}}/relationship/vpc`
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
hcloud EC ListEcnWithVpc --cli-profile=profileName --domain_id=value --ecn_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ecn_vpc_relationships.[N].id
    string    企业连接网络关联虚拟私有云ID
  ecn_vpc_relationships.[N].vpc_id
    string    虚拟私有云ID
  ecn_vpc_relationships.[N].subnet_id
    string    子网ID
  ecn_vpc_relationships.[N].local_subnet_list.[N]
    array<string>    本端子网列表
  ecn_vpc_relationships.[N].remote_subnet_list.[N]
    array<string>    对端子网列表
  ecn_vpc_relationships.[N].region_id
    string    区域ID
  ecn_vpc_relationships.[N].status
    string    状态
  ecn_vpc_relationships.[N].created_at
    string    创建时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ecn_vpc_relationships": [
    {
      "created_at": "2023-07-17T12:23:31.759Z",
      "id": "5ff424b7-f889-4969-bc8f-ff1ac5f70b9b",
      "local_subnet_list": [
        "192.168.1.0/24",
        "192.168.2.0/24"
      ],
      "region_id": "cn-north-4",
      "remote_subnet_list": [
        "192.168.3.0/24",
        "192.168.4.0/24"
      ],
      "status": "BIND_SUCCESS",
      "subnet_id": "8942a41f-97b9-4666-a960-7bda41d08580",
      "vpc_id": "d290f1ee-6c54-4b01-90e6-d701748f0851"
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
