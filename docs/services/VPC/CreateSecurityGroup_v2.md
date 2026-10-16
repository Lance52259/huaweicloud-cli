# CreateSecurityGroup

创建安全组。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/security-groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --security_group.name
    required    string    body    功能说明：安全组名称
    取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  --security_group.enterprise_project_id
    optional    string    body    功能说明：企业项目ID。创建安全组时，给安全组绑定企业项目ID。
    取值范围：最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。“0”表示默认企业项目。
    默认值：“0”
  --security_group.vpc_id
    optional    string    body    功能说明：安全组所在的vpc的资源标识
```

## 请求示例

```bash
hcloud VPC CreateSecurityGroup/v2 --cli-profile=profileName --project_id=value --security_group.name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  security_group.name
    string    安全组名称
  security_group.description
    string    安全组描述
  security_group.id
    string    安全组唯一标识
  security_group.vpc_id
    string    安全组所在的vpc的资源标识
  security_group.enterprise_project_id
    string    功能说明：企业项目ID。
    取值范围：最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。“0”表示默认企业项目。
  security_group.security_group_rules.[N].id
    string    安全组规则ID
  security_group.security_group_rules.[N].description
    string    功能说明：安全组规则描述
    取值范围：0-255个字符，支持数字、字母、中文字符
  security_group.security_group_rules.[N].security_group_id
    string    安全组ID
  security_group.security_group_rules.[N].direction
    string    功能说明：出入控制方向
    取值范围：
    - egress：出方向
    - ingress：入方向
  security_group.security_group_rules.[N].ethertype
    string    功能说明：IP协议类型
    取值范围：IPv4,IPv6
  security_group.security_group_rules.[N].protocol
    string    功能说明：协议类型
    取值范围：tcp、udp、icmp或IP协议编号（0~255）
    约束：为空表示支持所有协议
  security_group.security_group_rules.[N].port_range_min
    integer    功能说明：起始端口值
    取值范围：1~65535
    约束：不能大于port_range_max的值，为空表示所有端口，如果协议是icmp类型，取值范围请参见 [安全组规则icmp协议名称对应关系表](https://support.huaweicloud.com/api-vpc/vpc_api_0009.html)
  security_group.security_group_rules.[N].port_range_max
    integer    功能说明：结束端口值
    取值范围：1~65535
    约束：取值不能小于port_range_min的值，为空表示所有端口，如果协议是icmp类型，取值范围请参见 [安全组规则icmp协议名称对应关系表](https://support.huaweicloud.com/api-vpc/vpc_api_0009.html)
  security_group.security_group_rules.[N].remote_ip_prefix
    string    功能说明：远端IP地址，当direction是egress时为虚拟机访问端的地址，当direction是ingress时为访问虚拟机的地址
    取值范围：IP地址，或者cidr格式
    约束：和remote_group_id，remote_address_group_id互斥
  security_group.security_group_rules.[N].remote_group_id
    string    功能说明：对端安全组ID
    约束：和remote_ip_prefix，remote_address_group_id互斥
  security_group.security_group_rules.[N].remote_address_group_id
    string    功能说明：远端IP地址组ID
    约束：和remote_ip_prefix，remote_group_id互斥
  security_group.security_group_rules.[N].tenant_id
    string    安全组所属项目ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "security_group": {
    "description": "",
    "enterprise_project_id": "0aad99bc-f5f6-4f78-8404-c598d76b0ed2",
    "id": "16b6e77a-08fa-42c7-aa8b-106c048884e6",
    "name": "sg-01",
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
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
