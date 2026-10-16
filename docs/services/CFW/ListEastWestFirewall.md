# ListEastWestFirewall

获取东西向防火墙信息

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/firewall/east-west`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fw_instance_id
    required    string    query    **参数解释**：
    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --limit
    required    integer    query    **参数解释**：
    每页显示个数
    **约束限制**：
    不涉及
    **取值范围**：
    1-1024
    **默认取值**：
    不涉及
  --offset
    required    integer    query    **参数解释**：
    偏移量：指定返回记录的开始位置
    **约束限制**：
    必须为数字
    **取值范围**：
    大于或等于0
    **默认取值**：
    默认0
  --enterprise_project_id
    optional    string    query    **参数解释**：
    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取
    **约束限制**：
    用户未开启企业项目时为0
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud CFW ListEastWestFirewall --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ListEastWestFirewall --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fw_instance_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud CFW ListEastWestFirewall --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.object_id
    string    **参数解释**：
    防护对象id，是创建云防火墙后用于区分互联网边界防护和VPC边界防护的标志id，可通过调用[查询防火墙实例接口](ListFirewallDetail.xml)获得，通过返回值中的data.records.protect_objects.object_id（.表示各对象之间层级的区分）获得。type为0时，object_id为互联网边界防护对象ID，type为1时，object_id为VPC边界防护对象ID。此处仅取type为1的防护对象id，可通过data.records.protect_objects.type（.表示各对象之间层级的区分）获得。
    **取值范围**：
    不涉及
  data.project_id
    string    **参数解释**：
    项目ID，可以通过调用API获取，也可以从控制台获取。[项目ID获取方式](cfw_02_0015.xml)
    **取值范围**：
    不涉及
  data.status
    integer    **参数解释**：
    防护状态：
    不涉及
    **取值范围**：
    0：已开启防护
    1：未开启防护
  data.firewall_associated_subnets.[N].availability_zone
    string    **参数解释**：
    子网所在的可用区标识，从终端节点获取，参考[终端节点](cfw_02_0000.xml)
    **取值范围**：
    不涉及
  data.firewall_associated_subnets.[N].cidr
    string    **参数解释**：
    虚拟私有云下可用子网的范围
    **取值范围**：
    10.0.0.0/8~24
    172.16.0.0/12~24
    192.168.0.0/16~24
  data.firewall_associated_subnets.[N].name
    string    **参数解释**：
    子网名称
    **取值范围**：
    不涉及
  data.firewall_associated_subnets.[N].id
    string    **参数解释**：
    子网id
    **取值范围**：
    不涉及
  data.firewall_associated_subnets.[N].gateway_ip
    string    **参数解释**：
    子网的网关
    **取值范围**：
    子网网段cidr中的IP地址
  data.firewall_associated_subnets.[N].vpc_id
    string    **参数解释**：
    创建VPC产生的uuid
    **取值范围**：
    不涉及
  data.firewall_associated_subnets.[N].ipv6_enable
    boolean    **参数解释**：
    是否支持ipv6
    **取值范围**：
    - true：是
    - false：否
  data.er.id
    string    **参数解释**：
    ER ID，创建ER时产生的ID
    **取值范围**：
    不涉及
  data.er.name
    string    **参数解释**：
    ER名称
    **取值范围**：
    不涉及
  data.er.project_id
    string    **参数解释**：
    项目ID，可以通过调用API获取，也可以从控制台获取。[项目ID获取方式](cfw_02_0015.xml)
    **取值范围**：
    不涉及
  data.er.attachment_id
    string    **参数解释**：
    企业路由器连接id，该连接用于连接防火墙和企业路由器，此字段可在通过id在ER界面查询指定er后在管理连接界面查询连接了解连接具体情况。
    **取值范围**：
    不涉及
  data.inspection_vpc.id
    string    **参数解释**：
    创建引流VPC产生的随机UUID
    **取值范围**：
    不涉及
  data.inspection_vpc.name
    string    **参数解释**：
    引流VPC名称
    **取值范围**：
    不涉及
  data.inspection_vpc.cidr
    string    **参数解释**：
    虚拟私有云下可用子网的范围
    **取值范围**：
    10.0.0.0/8~24
    172.16.0.0/12~24
    192.168.0.0/16~24
  data.protect_infos.[N].protected_resource_type
    integer    **参数解释**：
    防护资源类
    **取值范围**：
    - 0：VPC
    - 1：VGW
    - 2：VPN
    - 3：PEERING
  data.protect_infos.[N].protected_resource_name
    string    **参数解释**：
    防护资源名称
    **取值范围**：
    不涉及
  data.protect_infos.[N].protected_resource_id
    string    **参数解释**：
    防护资源id
    **取值范围**：
    不涉及
  data.protect_infos.[N].protected_resource_nat_name
    string    **参数解释**：
    防护资源nat网关名称，专业版防火墙支持NAT规则，此字段表示防护连接的NAT的名称。
    **取值范围**：
    不涉及
  data.protect_infos.[N].protected_resource_nat_id
    string    **参数解释**：
    防护资源nat网关id，专业版防火墙支持NAT规则，此字段表示防护连接的NAT的id。
    **取值范围**：
    不涉及
  data.protect_infos.[N].protected_resource_project_id
    string    **参数解释**：
    防火墙支持跨账户防护，此处为防护资源租户id
    **取值范围**：
    不涉及
  data.protect_infos.[N].protected_resource_mode
    string    **参数解释**：
    防护资源模式，为er
    **取值范围**：
    不涉及
  data.protect_infos.[N].status
    integer    **参数解释**：
    防护资源的防护状态
    **取值范围**：
    - 0：已关联
    - 1：未关联
  data.total
    integer    **参数解释**：
    防护VPC总数
    **取值范围**：
    不涉及
  data.offset
    integer    **参数解释**：
    偏移量：指定返回记录的开始位置
    **取值范围**：
    大于或等于0
  data.limit
    integer    **参数解释**：
    每页显示个数
    **取值范围**：
    1-1024
  data.mode
    string    **参数解释**：
    防护模式，值为er
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "er": {
      "attachment_id": "e978c028-0ccf-4168-a015-0094ac631e88",
      "id": "f0f5275a-40aa-4d1e-ac78-2550f7818d43",
      "name": "er",
      "project_id": "5c69cf330cda42369cbd726ee1bc5e76"
    },
    "inspection_vpc": {
      "cidr": "10.13.13.0/24",
      "id": "3baa2248-03d4-47ac-aefa-ec6f9a30ed80",
      "name": "inspection-vpc"
    },
    "limit": 50,
    "mode": "er",
    "object_id": "6cc31075-0b03-461d-aa3a-73c4765bf9ac",
    "offset": 0,
    "project_id": "5c69cf330cda42369cbd726ee1bc5e76",
    "protect_infos": [
      {
        "protected_resource_id": "09b26b83-4b7c-499f-805b-50820900cd9f",
        "protected_resource_mode": "er",
        "protected_resource_name": "vpc-4",
        "protected_resource_project_id": "5c69cf330cda42369cbd726ee1bc5e76",
        "protected_resource_type": 0,
        "status": 0
      },
      {
        "protected_resource_id": "2956f917-af18-44a2-a0f2-f592633d4431",
        "protected_resource_mode": "er",
        "protected_resource_name": "vpc-t3",
        "protected_resource_project_id": "5c69cf330cda42369cbd726ee1bc5e76",
        "protected_resource_type": 0,
        "status": 0
      },
      {
        "protected_resource_id": "69d4c81f-80bd-4c28-9074-f26b400b3a34",
        "protected_resource_mode": "er",
        "protected_resource_name": "vpc-t2",
        "protected_resource_project_id": "5c69cf330cda42369cbd726ee1bc5e76",
        "protected_resource_type": 0,
        "status": 0
      },
      {
        "protected_resource_id": "e1b18d3e-8f7d-4c4e-a326-37db7bd89a3a",
        "protected_resource_mode": "er",
        "protected_resource_name": "vpc-t1",
        "protected_resource_project_id": "5c69cf330cda42369cbd726ee1bc5e76",
        "protected_resource_type": 0,
        "status": 0
      },
      {
        "protected_resource_id": "f91c1747-1325-4b39-9d58-7fac0bd2786f",
        "protected_resource_mode": "er",
        "protected_resource_name": "vpc-5",
        "protected_resource_project_id": "5c69cf330cda42369cbd726ee1bc5e76",
        "protected_resource_type": 0,
        "status": 0
      },
      {
        "protected_resource_id": "bd556a7d-447e-49eb-be17-f93af09769f5",
        "protected_resource_mode": "er",
        "protected_resource_name": "inspct-a",
        "protected_resource_project_id": "5c69cf330cda42369cbd726ee1bc5e76",
        "protected_resource_type": 0,
        "status": 1
      }
    ],
    "status": 0,
    "total": 6
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
