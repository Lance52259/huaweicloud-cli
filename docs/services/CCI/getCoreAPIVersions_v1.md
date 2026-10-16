# getCoreAPIVersions

get available API versions

- 云服务：CCI（CCI）
- 接口版本：v1
- 请求方式：`GET /api`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud CCI getCoreAPIVersions/v1 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apiVersion
    string    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources
  kind
    string    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  serverAddressByClientCIDRs.[N].clientCIDR
    string    The CIDR with which clients can match their IP to figure out the server address that they should use.
  serverAddressByClientCIDRs.[N].serverAddress
    string    Address of this server, suitable for a client that matches the above CIDR. This can be a hostname, hostname:port, IP or IP:port.
  versions.[N]
    array<string>    versions are the api versions that are available.
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "kind": "APIVersions",
  "serverAddressByClientCIDRs": [
    {
      "clientCIDR": "0.0.0.0/0",
      "serverAddress": "https://cci.cn-east-3.myhuaweicloud.com"
    }
  ],
  "versions": [
    "v1"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
