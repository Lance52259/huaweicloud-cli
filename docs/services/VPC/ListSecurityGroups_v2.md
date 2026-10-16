# ListSecurityGroups

查询安全组列表

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/security-groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    功能说明：企业项目ID。可以使用该字段过滤某个企业项目下的安全组。
    
    取值范围：最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。“0”表示默认企业项目。若需要查询当前用户所有企业项目绑定的安全组，或者企业项目子账号需要进行安全组列表展示，请传参all_granted_eps。
  --limit
    optional    integer    query    每页返回的个数
  --marker
    optional    string    query    分页查询起始的资源ID，为空时查询第一页
  --vpc_id
    optional    string    query    按照vpc_id过滤查询
```

## 请求示例

1. 执行 `hcloud VPC ListSecurityGroups/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC ListSecurityGroups/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "marker": "value",
    "vpc_id": "value"
  }
}
```

```bash
hcloud VPC ListSecurityGroups/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  security_groups.[N].name
    string    安全组名称
  security_groups.[N].description
    string    安全组描述
  security_groups.[N].id
    string    安全组唯一标识
  security_groups.[N].vpc_id
    string    安全组所在的vpc的资源标识
  security_groups.[N].enterprise_project_id
    string    功能说明：企业项目ID。
    取值范围：最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。“0”表示默认企业项目。
  security_groups.[N].security_group_rules.[N].id
    string    安全组规则ID
  security_groups.[N].security_group_rules.[N].description
    string    功能说明：安全组规则描述
    取值范围：0-255个字符，支持数字、字母、中文字符
  security_groups.[N].security_group_rules.[N].security_group_id
    string    安全组ID
  security_groups.[N].security_group_rules.[N].direction
    string    功能说明：出入控制方向
    取值范围：
    - egress：出方向
    - ingress：入方向
  security_groups.[N].security_group_rules.[N].ethertype
    string    功能说明：IP协议类型
    取值范围：IPv4,IPv6
  security_groups.[N].security_group_rules.[N].protocol
    string    功能说明：协议类型
    取值范围：tcp、udp、icmp或IP协议编号（0~255）
    约束：为空表示支持所有协议
  security_groups.[N].security_group_rules.[N].port_range_min
    integer    功能说明：起始端口值
    取值范围：1~65535
    约束：不能大于port_range_max的值，为空表示所有端口，如果协议是icmp类型，取值范围请参见 [安全组规则icmp协议名称对应关系表](https://support.huaweicloud.com/api-vpc/vpc_api_0009.html)
  security_groups.[N].security_group_rules.[N].port_range_max
    integer    功能说明：结束端口值
    取值范围：1~65535
    约束：取值不能小于port_range_min的值，为空表示所有端口，如果协议是icmp类型，取值范围请参见 [安全组规则icmp协议名称对应关系表](https://support.huaweicloud.com/api-vpc/vpc_api_0009.html)
  security_groups.[N].security_group_rules.[N].remote_ip_prefix
    string    功能说明：远端IP地址，当direction是egress时为虚拟机访问端的地址，当direction是ingress时为访问虚拟机的地址
    取值范围：IP地址，或者cidr格式
    约束：和remote_group_id，remote_address_group_id互斥
  security_groups.[N].security_group_rules.[N].remote_group_id
    string    功能说明：对端安全组ID
    约束：和remote_ip_prefix，remote_address_group_id互斥
  security_groups.[N].security_group_rules.[N].remote_address_group_id
    string    功能说明：远端IP地址组ID
    约束：和remote_ip_prefix，remote_group_id互斥
  security_groups.[N].security_group_rules.[N].tenant_id
    string    安全组所属项目ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "security_groups": [
    {
      "description": "qq",
      "enterprise_project_id ": "0aad99bc-f5f6-4f78-8404-c598d76b0ed2",
      "id": "16b6e77a-08fa-42c7-aa8b-106c048884e6",
      "name": "qq",
      "security_group_rules": [
        {
          "description": "",
          "direction": "egress",
          "ethertype": "IPv4",
          "id": "369e6499-b2cb-4126-972a-97e589692c62",
          "security_group_id": "16b6e77a-08fa-42c7-aa8b-106c048884e6"
        },
        {
          "description": "",
          "direction": "ingress",
          "ethertype": "IPv4",
          "id": "0222556c-6556-40ad-8aac-9fd5d3c06171",
          "remote_group_id": "16b6e77a-08fa-42c7-aa8b-106c048884e6",
          "security_group_id": "16b6e77a-08fa-42c7-aa8b-106c048884e6"
        }
      ],
      "vpc_id": "3ec3b33f-ac1c-4630-ad1c-7dba1ed79d85"
    },
    {
      "description": "qq",
      "enterprise_project_id ": "0",
      "id": "9c0f56be-a9ac-438c-8c57-fce62de19419",
      "name": "default",
      "security_group_rules": [
        {
          "description": "",
          "direction": "egress",
          "ethertype": "IPv4",
          "id": "95479e0a-e312-4844-b53d-a5e4541b783f",
          "security_group_id": "9c0f56be-a9ac-438c-8c57-fce62de19419"
        },
        {
          "description": "",
          "direction": "ingress",
          "ethertype": "IPv4",
          "id": "0c4a2336-b036-4fa2-bc3c-1a291ed4c431",
          "remote_group_id": "9c0f56be-a9ac-438c-8c57-fce62de19419",
          "security_group_id": "9c0f56be-a9ac-438c-8c57-fce62de19419"
        }
      ],
      "vpc_id": "13551d6b-755d-4757-b956-536f674975c0"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
