# ListClouddcnSubnets

查询clouddcn子网列表

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/vpc/clouddcn-subnets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页返回的个数
  --marker
    optional    string    query    分页查询起始的资源id，为空时查询第一页
  --vpc_id
    optional    string    query    按照vpc_id过滤查询
    企业项目细粒度授权场景下，该字段必传
```

## 请求示例

```bash
hcloud VPC ListClouddcnSubnets/v3 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  clouddcn_subnets.[N].id
    string    clouddcn子网ID
  clouddcn_subnets.[N].project_id
    string    功能说明：VPC所属的项目ID
  clouddcn_subnets.[N].name
    string    功能说明：子网名称
    取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  clouddcn_subnets.[N].description
    string    功能说明：子网描述
    取值范围：0-255个字符，不能包含“<”和“>”。
  clouddcn_subnets.[N].cidr
    string    功能说明：子网的网段
    取值范围：必须在vpc对应cidr范围内
    约束：必须是cidr格式。掩码长度不能大于28
  clouddcn_subnets.[N].gateway_ip
    string    功能说明：子网的网关
    取值范围：子网网段中的IP地址
    约束：必须是ip格式
  clouddcn_subnets.[N].dns_nameservers.[N]
    array<string>    clouddcn子网dns服务器地址列表
  clouddcn_subnets.[N].vpc_id
    string    clouddcn子网所在VPC标识
  clouddcn_subnets.[N].created_at
    string    功能说明：资源创建UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  clouddcn_subnets.[N].updated_at
    string    功能说明：资源更新UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  clouddcn_subnets.[N].availability_zone
    string    功能说明：可用区
  clouddcn_subnets.[N].tags.[N].key
    string    -
  clouddcn_subnets.[N].tags.[N].value
    string    -
  clouddcn_subnets.[N].enterprise_project_id
    string    功能说明：对接TPS
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "clouddcn_subnets": [
    {
      "availability_zone": "az1",
      "cidr": "192.168.20.0/24",
      "created_at": "2021-04-16T01:25:20",
      "dns_nameservers": [
        "114.114.114.114",
        "114.114.115.115"
      ],
      "enterprise_project_id": "4b9fd521-9433-b168-3df1-953c64b84321",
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
      "updated_at": "2021-08-08T02:18:02",
      "vpc_id": "3ec3b33f-ac1c-4630-ad1c-7dba1ed79d85"
    },
    {
      "availability_zone": "az1",
      "cidr": "192.168.1.0/24",
      "created_at": "2023-04-16T01:25:20",
      "dns_nameservers": [
        "114.114.114.114",
        "114.114.115.115"
      ],
      "enterprise_project_id": "4wwfd521-9433-b168-3df1-953c64b8f930",
      "gateway_ip": "192.168.1.1",
      "id": "531dec0f-3116-411b-a21b-e612e42349fd",
      "name": "clouddcn-subnet02",
      "project_id": "087679f0aa80d32a2f4ec0172f5e902b",
      "tags": [
        {
          "key": "test_key",
          "value": "test_value"
        }
      ],
      "updated_at": "2023-08-08T02:18:02",
      "vpc_id": "3ec3b33f-ac1c-4630-ad1c-7dba1ed79d85"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
