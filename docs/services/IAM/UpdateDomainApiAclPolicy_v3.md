# UpdateDomainApiAclPolicy

该接口可以用于[管理员](https://support.huaweicloud.com/usermanual-iam/iam_01_0001.html)修改账号接口访问策略。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`PUT /v3.0/OS-SECURITYPOLICY/domains/{{domain_id}}/api-acl-policy`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    账号ID，获取方式请参见：[获取账号ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
  --api_acl_policy.allow_address_netmasks.[N].address_netmask
    optional    string    body    IP地址或网段,例如:192.168.0.1/24。
  --api_acl_policy.allow_address_netmasks.[N].description
    optional    string    body    描述信息。
  --api_acl_policy.allow_ip_ranges.[N].description
    optional    string    body    描述信息。
  --api_acl_policy.allow_ip_ranges.[N].ip_range
    optional    string    body    IP地址区间,例如:0.0.0.0-255.255.255.255。
  --api_acl_policy.allow_vpc_endpoints.[N].description
    optional    string    body    描述信息。
  --api_acl_policy.allow_vpc_endpoints.[N].vpc_endpoint_id
    optional    string    body    VPC端点，例如：8di3jdu38d7jhfa7df68adyfiadfia6d。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IAM UpdateDomainApiAclPolicy/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM UpdateDomainApiAclPolicy/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "api_acl_policy": {
      "allow_address_netmasks": [
        {
          "address_netmask": "192.168.0.1/24",
          "description": "string"
        }
      ],
      "allow_ip_ranges": [
        {
          "description": "string",
          "ip_range": "0.0.0.0-255.255.255.255"
        }
      ],
      "allow_vpc_endpoints": [
        {
          "description": "string",
          "vpc_endpoint_id": "8di3jdu38d7jhfa7df68adyfiadfia6d"
        }
      ]
    }
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IAM UpdateDomainApiAclPolicy/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  api_acl_policy.allow_address_netmasks.[N].address_netmask
    string    IP地址或网段，例如：192.168.0.1/24。
  api_acl_policy.allow_address_netmasks.[N].description
    string    描述信息。
  api_acl_policy.allow_ip_ranges.[N].description
    string    描述信息。
  api_acl_policy.allow_ip_ranges.[N].ip_range
    string    IP地址区间，例如：0.0.0.0-255.255.255.255。
  api_acl_policy.allow_vpc_endpoints.[N].description
    string    描述信息。
  api_acl_policy.allow_vpc_endpoints.[N].vpc_endpoint_id
    string    VPC端点，例如：8di3jdu38d7jhfa7df68adyfiadfia6d。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "api_acl_policy": {
    "allow_address_netmasks": [
      {
        "address_netmask": "192.168.0.1/23",
        "description": ""
      },
      {
        "address_netmask": "192.168.0.1/24",
        "description": ""
      }
    ],
    "allow_ip_ranges": [
      {
        "description": "",
        "ip_range": "0.0.0.0-255.255.255.255"
      },
      {
        "description": "",
        "ip_range": "0.0.0.0-255.255.255.253"
      }
    ]
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "IAM.0072",
  "error_msg": "'%(key)s' is a required property."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "IAM.0006",
  "error_msg": "An unexpected error prevented the server from fulfilling your request."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
