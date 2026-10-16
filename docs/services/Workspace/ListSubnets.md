# ListSubnets

查询子网列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/subnets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone_id
    optional    string    query    可用区id。
  --vpc_id
    optional    string    query    虚拟私有云ID。
```

## 请求示例

```bash
hcloud Workspace ListSubnets --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  subnets.[N].id
    string    子网ID。
  subnets.[N].unused
    boolean    是否未被workspace真正使用。如果未使用，则表示可以从workspace中删除。
  subnets.[N].checked
    boolean    是否已被workspace选择使用。
  subnets.[N].vpc_id
    string    VPC ID。
  subnets.[N].name
    string    子网名称。
  subnets.[N].cidr
    string    子网网段。
  subnets.[N].gateway_ip
    string    子网网关。
  subnets.[N].dhcp_enable
    boolean    是否支持DHCP。
  subnets.[N].ipv6_enable
    boolean    是否支持IPV6。
  subnets.[N].primary_dns
    string    主DNS。
  subnets.[N].secondary_dns
    string    备DNS。
  subnets.[N].status
    string    子网状态。
  subnets.[N].availability_zone
    string    可用区。
  subnets.[N].neutron_subnet_id
    string    网络id。
  subnets.[N].neutron_ipv6_subnet_id
    string    ipv6网络id。
  subnets.[N].description
    string    描述。
  subnet_size
    integer    子网数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "subnets": [
    {
      "availability_zone": "cn-north-7a",
      "cidr": "192.168.2.0/24",
      "description": "aabb",
      "dhcp_enable": "true",
      "gateway_ip": "192.168.2.1",
      "id": "63cdf62c-6114-469d-a16d-9b8128e75106",
      "ipv6_enable": "false",
      "name": "subnet-cyctest",
      "neutron_subnet_id": "6081c420-23cb-4741-9bfd-743e71372604",
      "primary_dns": "100.79.1.250",
      "status": "ACTIVE",
      "vpc_id": "210a7165-439f-46ea-96a8-3ba3981b6f49"
    },
    {
      "availability_zone": "cn-north-7a",
      "cidr": "192.168.0.0/24",
      "description": "test",
      "dhcp_enable": true,
      "gateway_ip": "192.168.0.1",
      "id": "7f8022b3-937d-4259-8459-b58ce160dca5",
      "ipv6_enable": false,
      "name": "subnet-sce01",
      "neutron_subnet_id": "f002b78d-bba3-4e78-95ad-60448b5c5d56",
      "primary_dns": "100.79.1.250",
      "status": "ACTIVE",
      "vpc_id": "46eddaf2-fb03-4645-8d23-5f741aee76ed"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
