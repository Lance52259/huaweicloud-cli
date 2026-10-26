# CreateNetwork

在指定VPC下创建内部网络。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/orchestration/v3.0/fcvpc/networks`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --region
    required    string    header    地域。
  --X-Language
    optional    string    header    语言信息。
  --cloud_infra_id
    required    string    body    云资源池ID。
  --dvs_urn
    required    string    body    关联的DVS标识。
  --name
    required    string    body    网络名称。由中文字符、字母字符、数字、中划线及下划线组成，长度范围是1-64个字符。
  --vlan
    required    integer    body    VLAN ID。
  --vpc_id
    required    string    body    VPC ID。
  --description
    optional    string    body    网络描述。长度范围0-1024个字符。不能包含<和>。
  --ipv4_primary_dns
    optional    string    body    IPv4协议的首选DNS服务器地址。
  --ipv4_second_dns
    optional    string    body    IPv4协议的备选DNS服务器地址。
  --ipv4_subnet.allocation_pools.[N].end
    optional    string    body    结束IP地址。
  --ipv4_subnet.allocation_pools.[N].start
    optional    string    body    起始IP地址。
  --ipv4_subnet.cidr
    optional    string    body    子网/掩码。
  --ipv4_subnet.gateway_ip
    optional    string    body    网关。
  --ipv4_subnet.ip_allocation_policy
    optional    integer    body    IP地址分配方式：1表示静态注入，2表示手动。
  --ipv6_primary_dns
    optional    string    body    IPv6协议的首选DNS服务器地址。
  --ipv6_second_dns
    optional    string    body    IPv6协议的备选DNS服务器地址。
  --ipv6_subnet.allocation_pools.[N].end
    optional    string    body    结束IP地址。
  --ipv6_subnet.allocation_pools.[N].start
    optional    string    body    起始IP地址。
  --ipv6_subnet.cidr
    optional    string    body    子网/掩码。
  --ipv6_subnet.gateway_ip
    optional    string    body    网关。
  --ipv6_subnet.ip_allocation_policy
    optional    integer    body    IP地址分配方式：1表示静态注入，2表示手动。
  --qos_id
    optional    string    body    关联的Qos ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS CreateNetwork --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS CreateNetwork --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cloud_infra_id": "value",
    "description": "value",
    "dvs_urn": "value",
    "ipv4_primary_dns": "value",
    "ipv4_second_dns": "value",
    "ipv4_subnet": {
      "allocation_pools": [
        {
          "end": "value",
          "start": "value"
        }
      ],
      "cidr": "value",
      "gateway_ip": "value",
      "ip_allocation_policy": 1
    },
    "ipv6_primary_dns": "value",
    "ipv6_second_dns": "value",
    "ipv6_subnet": {
      "allocation_pools": [
        {
          "end": "value",
          "start": "value"
        }
      ],
      "cidr": "value",
      "gateway_ip": "value",
      "ip_allocation_policy": 1
    },
    "name": "value",
    "qos_id": "value",
    "vlan": 1,
    "vpc_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS CreateNetwork --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "uri": "30000000223",
  "urn": "5e36b994-fa91-4ae8-b177-483074c04b35"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
