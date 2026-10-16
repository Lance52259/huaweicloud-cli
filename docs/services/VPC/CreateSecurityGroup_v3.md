# CreateSecurityGroup

创建安全组

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/vpc/security-groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --security_group.name
    required    string    body    功能描述：安全组名称
    取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  --dry_run
    optional    boolean    body    功能说明：是否只预检此次请求
    取值范围：
    -true：发送检查请求，不会创建安全组。检查项包括是否填写了必需参数、请求格式、业务限制。如果检查不通过，则返回对应错误。如果检查通过，则返回响应码202。
    -false（默认值）：发送正常请求，并直接创建安全组。
  --security_group.description
    optional    string    body    功能说明：安全组的描述信息
    取值范围：0-255个字符，不能包含“<”和“>”
  --security_group.enterprise_project_id
    optional    string    body    功能说明：企业项目ID。创建安全组时，给安全组绑定企业项目ID。
    取值范围：最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。“0”表示默认企业项目。
  --security_group.tags.[N].key
    optional    string    body    功能说明：标签键
    约束：同一资源的key值不能重复。
  --security_group.tags.[N].value
    optional    string    body    功能说明：标签值
```

## 请求示例

1. 执行 `hcloud VPC CreateSecurityGroup/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC CreateSecurityGroup/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "dry_run": true,
    "security_group": {
      "description": "value",
      "enterprise_project_id": "value",
      "name": "value",
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ]
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VPC CreateSecurityGroup/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  request_id
    string    请求Id
  security_group.id
    string    功能描述：安全组对应的唯一标识
    取值范围：带“-”的标准UUID格式
  security_group.name
    string    功能说明：安全组名称
    取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  security_group.description
    string    功能说明：安全组的描述信息
    取值范围：0-255个字符，不能包含“<”和“>”
  security_group.project_id
    string    功能说明：安全组所属的项目ID
  security_group.created_at
    string    功能说明：安全组创建时间
    取值范围：UTC时间格式：yyyy-MM-ddTHH:mm:ss
  security_group.updated_at
    string    功能说明：安全组更新时间
    取值范围：UTC时间格式：yyyy-MM-ddTHH:mm:ss
  security_group.enterprise_project_id
    string    功能说明：安全组所属的企业项目ID。
    取值范围：最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。“0”表示默认企业项目。
  security_group.tags.[N].key
    string    功能说明：标签键
    约束：同一资源的key值不能重复。
  security_group.tags.[N].value
    string    功能说明：标签值
  security_group.security_group_rules.[N].id
    string    功能描述：安全组规则对应的唯一标识
    取值范围：带“-”的标准UUID格式
  security_group.security_group_rules.[N].description
    string    功能说明：安全组的描述信息
    取值范围：0-255个字符，不能包含“<”和“>”
  security_group.security_group_rules.[N].security_group_id
    string    功能说明：安全组规则所属的安全组ID
  security_group.security_group_rules.[N].direction
    string    功能说明：安全组规则的出入控制方向
    取值范围：ingress 表示入方向；egress 表示出方向
  security_group.security_group_rules.[N].protocol
    string    功能说明：协议类型
    取值范围：icmp、tcp、udp、icmpv6或IP协议号
    约束：为空表示支持所有协议。协议为icmpv6时，网络类型应该为IPv6；协议为icmp时，网络类型应该为IPv4
  security_group.security_group_rules.[N].ethertype
    string    功能说明：IP地址协议类型
    取值范围：IPv4，IPv6
    约束：不填默认值为IPv4
  security_group.security_group_rules.[N].multiport
    string    功能说明：端口取值范围
    取值范围：支持单端口(80)，连续端口(1-30)以及不连续端口(22,3389,80)
  security_group.security_group_rules.[N].action
    string    功能说明：安全组规则生效策略
    取值范围：allow 允许，deny 拒绝
    约束：默认值为deny
  security_group.security_group_rules.[N].priority
    integer    功能说明：优先级
    取值范围：1~100，1代表最高优先级
  security_group.security_group_rules.[N].remote_group_id
    string    功能说明：远端安全组ID，表示该安全组内的流量允许或拒绝
    取值范围：租户下存在的安全组ID
    约束：与remote_ip_prefix，remote_address_group_id功能互斥
  security_group.security_group_rules.[N].remote_ip_prefix
    string    功能说明：远端IP地址，当direction是egress时为虚拟机访问端的地址，当direction是ingress时为访问虚拟机的地址
    取值范围：IP地址，或者cidr格式
    约束：与remote_group_id、remote_address_group_id互斥
  security_group.security_group_rules.[N].remote_address_group_id
    string    功能说明：远端地址组ID
    取值范围：租户下存在的地址组ID
    约束：与remote_ip_prefix，remote_group_id功能互斥
  security_group.security_group_rules.[N].created_at
    string    功能说明：安全组规则创建时间
    取值范围：UTC时间格式：yyyy-MM-ddTHH:mm:ss
  security_group.security_group_rules.[N].updated_at
    string    功能说明：安全组规则更新时间
    取值范围：UTC时间格式：yyyy-MM-ddTHH:mm:ss
  security_group.security_group_rules.[N].project_id
    string    功能说明：安全组规则所属项目ID
  security_group.security_group_rules.[N].enabled
    boolean    功能说明：是否启用安全组规则。
    取值范围：true, false。
    约束：默认值为true。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "request_id": "a8cf4f79ca3c22ca685e7e8872e8c20b",
  "security_group": {
    "created_at": "2020-07-09T05:56:27Z",
    "description": "security group description",
    "enterprise_project_id": "0",
    "id": "69c999ad-d9ef-4d79-94fd-35e6ceb75325",
    "name": "security_group_1",
    "project_id": "060576782980d5762f9ec014dd2f1148",
    "security_group_rules": [
      {
        "action": "allow",
        "created_at": "2020-07-09T05:56:27Z",
        "description": "",
        "direction": "ingress",
        "enabled": true,
        "ethertype": "IPv6",
        "id": "f11a3824-ac19-4fad-b4f1-c5f4a6dd0a80",
        "multiport": null,
        "priority": 100,
        "project_id": "060576782980d5762f9ec014dd2f1148",
        "protocol": null,
        "remote_address_group_id": null,
        "remote_group_id": "69c999ad-d9ef-4d79-94fd-35e6ceb75325",
        "remote_ip_prefix": null,
        "security_group_id": "69c999ad-d9ef-4d79-94fd-35e6ceb75325",
        "updated_at": "2020-07-09T05:56:27Z"
      },
      {
        "action": "allow",
        "created_at": "2020-07-09T05:56:27Z",
        "description": "",
        "direction": "egress",
        "enabled": true,
        "ethertype": "IPv6",
        "id": "3d6480e8-9ea4-46dc-bb1b-8db190cd5677",
        "multiport": null,
        "priority": 100,
        "project_id": "060576782980d5762f9ec014dd2f1148",
        "protocol": null,
        "remote_address_group_id": null,
        "remote_group_id": null,
        "remote_ip_prefix": null,
        "security_group_id": "69c999ad-d9ef-4d79-94fd-35e6ceb75325",
        "updated_at": "2020-07-09T05:56:27Z"
      },
      {
        "action": "allow",
        "created_at": "2020-07-09T05:56:27Z",
        "description": "",
        "direction": "egress",
        "enabled": true,
        "ethertype": "IPv4",
        "id": "9581f18c-1fdd-43da-ace9-7758a56ef28a",
        "multiport": null,
        "priority": 100,
        "project_id": "060576782980d5762f9ec014dd2f1148",
        "protocol": null,
        "remote_address_group_id": null,
        "remote_group_id": null,
        "remote_ip_prefix": null,
        "security_group_id": "69c999ad-d9ef-4d79-94fd-35e6ceb75325",
        "updated_at": "2020-07-09T05:56:27Z"
      },
      {
        "action": "allow",
        "created_at": "2020-07-09T05:56:27Z",
        "description": "",
        "direction": "ingress",
        "enabled": true,
        "ethertype": "IPv4",
        "id": "a3ba270e-e58b-432d-a912-aeb7eace9fb8",
        "multiport": null,
        "priority": 100,
        "project_id": "060576782980d5762f9ec014dd2f1148",
        "protocol": null,
        "remote_address_group_id": null,
        "remote_group_id": "69c999ad-d9ef-4d79-94fd-35e6ceb75325",
        "remote_ip_prefix": null,
        "security_group_id": "69c999ad-d9ef-4d79-94fd-35e6ceb75325",
        "updated_at": "2020-07-09T05:56:27Z"
      }
    ],
    "updated_at": "2020-07-09T05:56:27Z"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
