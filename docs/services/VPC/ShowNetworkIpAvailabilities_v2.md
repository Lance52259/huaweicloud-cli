# ShowNetworkIpAvailabilities

显示一个指定网络中的IPv4地址使用情况。
包括此网络中的IP总数以及已用IP总数，以及网络下每一个子网的IP地址总数和可用IP地址总数。

> 须知

- 系统预留地址指的是子网的第1个以及最后4个地址，一般用于网关、DHCP等服务。
- 这里以及下文描述的IP地址总数、已用IP地址总数不包含系统预留地址。
- 在分配IP时，用户可以指定系统预留的IP地址。但是不论IP是如何分配的，只要是处于系统预留IP地址段的IP均不会被统计到已用IP地址数目和IP地址总数中。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`GET /v2.0/network-ip-availabilities/{{network_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --network_id
    required    string    path    网络ID
```

## 请求示例

```bash
hcloud VPC ShowNetworkIpAvailabilities/v2 --cli-profile=profileName --network_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  network_ip_availability.network_id
    string    网络ID
  network_ip_availability.network_name
    string    网络名称
  network_ip_availability.tenant_id
    string    项目ID
  network_ip_availability.total_ips
    integer    网络中IP总数（不包含系统预留地址）
  network_ip_availability.used_ips
    integer    网络中已经使用的IP数目（不包含系统预留地址）
  network_ip_availability.subnet_ip_availability.[N].used_ips
    integer    子网中已经使用的IP数目（不包含系统预留地址）
  network_ip_availability.subnet_ip_availability.[N].subnet_id
    string    子网ID
  network_ip_availability.subnet_ip_availability.[N].subnet_name
    string    子网名称
  network_ip_availability.subnet_ip_availability.[N].ip_version
    integer    子网的IP版本，取值为4或者6
  network_ip_availability.subnet_ip_availability.[N].cidr
    string    子网的CIDR
  network_ip_availability.subnet_ip_availability.[N].total_ips
    integer    子网中IP总数（不包含系统预留地址）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "network_ip_availability": {
    "network_id": "6b50d967-779c-40c9-a157-de1df3c17043",
    "network_name": "pch_test_003",
    "subnet_ip_availability": [
      {
        "cidr": "10.0.0.0/8",
        "ip_version": 4,
        "subnet_id": "98e343d1-3cb8-4f69-9cd1-00569819480f",
        "subnet_name": "",
        "total_ips": 300,
        "used_ips": 4
      }
    ],
    "tenant_id": "7c4b23cb125d481c95cbe4f91b2c11cd",
    "total_ips": 300,
    "used_ips": 4
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
