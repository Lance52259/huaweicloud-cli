# UpdateDomainConsoleAclPolicy

该接口可以用于[管理员](https://support.huaweicloud.com/usermanual-iam/iam_01_0001.html)修改账号控制台访问策略。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`PUT /v3.0/OS-SECURITYPOLICY/domains/{{domain_id}}/console-acl-policy`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID，获取方式请参见：[获取账号ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
  --console_acl_policy.allow_address_netmasks.[N].address_netmask
    optional    string    body    IP地址或网段,例如:192.168.0.1/24。
  --console_acl_policy.allow_address_netmasks.[N].description
    optional    string    body    描述信息。
  --console_acl_policy.allow_address_netmasks_ipv6.[N].address_netmask
    optional    string    body    IPv6地址或网段，例如： 0000:0000:0000:0000:0000:0000:0000:0000/126。
  --console_acl_policy.allow_address_netmasks_ipv6.[N].description
    optional    string    body    描述信息。
  --console_acl_policy.allow_ip_ranges.[N].description
    optional    string    body    描述信息。
  --console_acl_policy.allow_ip_ranges.[N].ip_range
    optional    string    body    IP地址区间,例如:0.0.0.0-255.255.255.255。
  --console_acl_policy.allow_ip_ranges_ipv6.[N].description
    optional    string    body    描述信息。
  --console_acl_policy.allow_ip_ranges_ipv6.[N].ip_range
    optional    string    body    IPv6地址区间，例如： 0000:0000:0000:0000:0000:0000:0000:0000-FFFF:FFFF:FFFF:FFFF:FFFF:FFFF:FFFF:FFFF。
```

## 请求示例

1. 执行 `hcloud IAM UpdateDomainConsoleAclPolicy/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM UpdateDomainConsoleAclPolicy/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "console_acl_policy": {
      "allow_address_netmasks": [
        {
          "address_netmask": "value",
          "description": "value"
        }
      ],
      "allow_address_netmasks_ipv6": [
        {
          "address_netmask": "value",
          "description": "value"
        }
      ],
      "allow_ip_ranges": [
        {
          "description": "value",
          "ip_range": "value"
        }
      ],
      "allow_ip_ranges_ipv6": [
        {
          "description": "value",
          "ip_range": "value"
        }
      ]
    }
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud IAM UpdateDomainConsoleAclPolicy/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  console_acl_policy.allow_address_netmasks.[N].address_netmask
    string    IP地址或网段，例如：192.168.0.1/24。
  console_acl_policy.allow_address_netmasks.[N].description
    string    描述信息。
  console_acl_policy.allow_ip_ranges.[N].description
    string    描述信息。
  console_acl_policy.allow_ip_ranges.[N].ip_range
    string    IP地址区间，例如：0.0.0.0-255.255.255.255。
  console_acl_policy.allow_address_netmasks_ipv6.[N].address_netmask
    string    IPv6地址或网段，例如： 0000:0000:0000:0000:0000:0000:0000:0000/126。
  console_acl_policy.allow_address_netmasks_ipv6.[N].description
    string    描述信息。
  console_acl_policy.allow_ip_ranges_ipv6.[N].description
    string    描述信息。
  console_acl_policy.allow_ip_ranges_ipv6.[N].ip_range
    string    IPv6地址区间，例如： 0000:0000:0000:0000:0000:0000:0000:0000-FFFF:FFFF:FFFF:FFFF:FFFF:FFFF:FFFF:FFFF。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "console_acl_policy": {
    "allow_address_netmasks": [
      {
        "address_netmask": "192.168.0.2/23",
        "description": ""
      },
      {
        "address_netmask": "192.168.0.1/24",
        "description": ""
      }
    ],
    "allow_address_netmasks_ipv6": [
      {
        "address_netmask": "0000:0000:0000:0000:0000:0000:0000:0000/126",
        "description": ""
      },
      {
        "address_netmask": "0000:0000:0000:0000:0000:0000:0000:0000/125",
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
    ],
    "allow_ip_ranges_ipv6": [
      {
        "description": "",
        "ip_range": "0000:0000:0000:0000:0000:0000:0000:0000-FFFF:FFFF:FFFF:FFFF:FFFF:FFFF:FFFF:FFFF"
      },
      {
        "description": "",
        "ip_range": "0000:0000:0000:0000:0000:0000:0000:0000-FFFF:FFFF:FFFF:FFFF:FFFF:FFFF:FFFF:AAAA"
      }
    ],
    "allow_vpc_endpoints": [
      {
        "description": "",
        "vpc_endpoint_id": "8di3jdu-38d7-jhfa-7df6-8adyfiadfia6d"
      },
      {
        "description": "",
        "vpc_endpoint_id": "23i3jdu-38d7-jhfa-7df6-8adyfiadfia8j"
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
