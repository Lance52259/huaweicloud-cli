# GetAvailableVpcs

根据实例ID和管理网子网信息，返回可用的数据子网。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/available-vpcs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    主实例ID
  --vpc_id
    optional    string    query    如果传入vpc_id, 则只返回该VPC下的可用子网
  --vpc_name
    optional    string    query    如果传入vpc_name, 则只返回该name对应的VPC下的可用子网
```

## 请求示例

```bash
hcloud RDS GetAvailableVpcs --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "vpcs": [
    {
      "id": "bb8b3156-e97e-4ff7-a56f-b90d7516636a",
      "name": "vpc-ddm-192",
      "subnets": [
        {
          "availability_zone": "az1xahz",
          "cidr": "192.168.192.0/18",
          "dhcp_enable": true,
          "gateway_ip": "192.168.192.1",
          "id": "d709e489-48db-4586-b170-b7eeed4e5b23",
          "ipv6_enable": false,
          "name": "subnet-ddm-192"
        }
      ]
    },
    {
      "id": "777ba07b-eed9-45d9-a1c6-ab1b600e9501",
      "name": "vpc-cz2",
      "subnets": [
        {
          "availability_zone": "az1xahz",
          "cidr": "192.168.20.0/24",
          "dhcp_enable": true,
          "gateway_ip": "192.168.20.1",
          "id": "00f569ed-f8c5-4ebf-a4af-625179fef160",
          "ipv6_enable": false,
          "name": "az1"
        }
      ]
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
