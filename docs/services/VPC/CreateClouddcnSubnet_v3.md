# CreateClouddcnSubnet

创建clouddcn子网。

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/vpc/clouddcn-subnets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --clouddcn_subnet.cidr
    required    string    body    功能说明：clouddcn子网的网段
    取值范围：必须在vpc对应cidr范围内，不能和同vpc下其他普通子网的网段冲突
    约束：必须是cidr格式。掩码长度不能大于28
  --clouddcn_subnet.gateway_ip
    required    string    body    功能说明：clouddcn子网的网关
    取值范围：clouddcn子网网段中的IP地址
    约束：必须是ip格式
  --clouddcn_subnet.name
    required    string    body    功能说明：clouddcn子网名称
    取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  --clouddcn_subnet.vpc_id
    required    string    body    clouddcn子网所在VPC标识
  --clouddcn_subnet.availability_zone
    optional    string    body    功能说明：可用区
  --clouddcn_subnet.description
    optional    string    body    功能说明：clouddcn子网描述
    取值范围：0-255个字符，不能包含“<”和“>”。
  --clouddcn_subnet.dns_nameservers.[N]
    optional    array<string>    body    功能说明：clouddcn子网dns服务器地址的集合；如果想使用两个以上dns服务器，请使用该字段
    约束：是子网dns服务器地址1跟子网dns服务器地址2的合集的父集，不支持IPv6地址。
    默认值：不填时为空，无法使用云内网DNS功能
    [内网DNS地址请参见](https://support.huaweicloud.com/dns_faq/dns_faq_002.html)
    [通过API获取请参见](https://support.huaweicloud.com/api-dns/dns_api_69001.html)
  --clouddcn_subnet.tags.[N].key
    optional    string    body    -
  --clouddcn_subnet.tags.[N].value
    optional    string    body    -
```

## 请求示例

1. 执行 `hcloud VPC CreateClouddcnSubnet/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC CreateClouddcnSubnet/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "clouddcn_subnet": {
      "availability_zone": "value",
      "cidr": "value",
      "description": "value",
      "dns_nameservers": [
        {}
      ],
      "gateway_ip": "value",
      "name": "value",
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ],
      "vpc_id": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VPC CreateClouddcnSubnet/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  clouddcn_subnet.id
    string    clouddcn子网ID
  clouddcn_subnet.project_id
    string    功能说明：VPC所属的项目ID
  clouddcn_subnet.name
    string    功能说明：子网名称
    取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  clouddcn_subnet.description
    string    功能说明：子网描述
    取值范围：0-255个字符，不能包含“<”和“>”。
  clouddcn_subnet.cidr
    string    功能说明：子网的网段
    取值范围：必须在vpc对应cidr范围内
    约束：必须是cidr格式。掩码长度不能大于28
  clouddcn_subnet.gateway_ip
    string    功能说明：子网的网关
    取值范围：子网网段中的IP地址
    约束：必须是ip格式
  clouddcn_subnet.dns_nameservers.[N]
    array<string>    clouddcn子网dns服务器地址列表
  clouddcn_subnet.vpc_id
    string    clouddcn子网所在VPC标识
  clouddcn_subnet.created_at
    string    功能说明：资源创建UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  clouddcn_subnet.updated_at
    string    功能说明：资源更新UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  clouddcn_subnet.availability_zone
    string    功能说明：可用区
  clouddcn_subnet.tags.[N].key
    string    -
  clouddcn_subnet.tags.[N].value
    string    -
  clouddcn_subnet.enterprise_project_id
    string    功能说明：对接TPS
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "clouddcn_subnet": {
    "availability_zone": "az1",
    "cidr": "192.168.20.0/24",
    "description": "",
    "dns_nameservers": [
      "114.xx.xx.114",
      "1114.xx.xx.115"
    ],
    "enterprise_project_id": "4wwfd521-9433-b168-3df1-953c64b8f930",
    "gateway_ip": "192.168.20.1",
    "id": "4779ab1c-7c1a-44b1-a02e-93dfc361b32d",
    "name": "clouddcn-subnet01",
    "project_id": "087679f0aa80d32a2f4ec0172f5e902b",
    "tags": [
      {
        "key": "test_key",
        "value": "test_value"
      }
    ],
    "vpc_id": "3ec3b33f-ac1c-4630-ad1c-7dba1ed79d85"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
