# ListEips

弹性IP列表查询

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eips/protect`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    每页显示个数，范围为1-1024
  --object_id
    required    string    query    防护对象id，是创建云防火墙后用于区分互联网边界防护和VPC边界防护的标志id，可通过调用[查询防火墙实例接口](ListFirewallDetail.xml)获得，通过返回值中的data.records.protect_objects.object_id（.表示各对象之间层级的区分）获得，type为0时，object_id为互联网边界防护对象ID，type为1时，object_id为VPC边界防护对象ID。此处仅取type为0的防护对象id，可通过data.records.protect_objects.type（.表示各对象之间层级的区分）获得。
  --offset
    required    integer    query    偏移量：指定返回记录的开始位置，必须为数字，取值范围为大于或等于0，默认0
  --address_type
    optional    integer    query    地址类型0 ipv4，1 ipv6
  --device_key
    optional    string    query    设备关键字，是eip绑定的资产的名称或id，可通过EIP服务的查询弹性公网IP列表接口获取，通过返回值中的publicips.id（.表示各对象之间层级的区分）获得
  --enterprise_project_id
    optional    string    query    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取，用户未开启企业项目时为0
  --eps_id
    optional    string    query    弹性公网ip的企业项目id，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取，租户未开启企业项目时为0
  --fw_instance_id
    optional    string    query    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
  --fw_key_word
    optional    string    query    防火墙关键字，可使用防火墙ID或名称查询，可通过[防火墙ID获取方式](cfw_02_0028.xml)
  --key_word
    optional    string    query    查询防护EIP列表关键字，可选用弹性公网ID和弹性公网IP
  --status
    optional    string    query    防护状态 null-全部 0-开启防护 1-关闭防护
  --sync
    optional    integer    query    是否同步租户EIP数据 0-不同步 1-同步
  --tags
    optional    string    query    标签列表信息可通过查询EIP服务界面列表标签页签获得
```

## 请求示例

1. 执行 `hcloud CFW ListEips --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ListEips --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "address_type": 1,
    "device_key": "value",
    "enterprise_project_id": "value",
    "eps_id": "value",
    "fw_instance_id": "value",
    "fw_key_word": "value",
    "key_word": "value",
    "limit": 1,
    "object_id": "value",
    "offset": 1,
    "status": "value",
    "sync": 1,
    "tags": "value"
  }
}
```

```bash
hcloud CFW ListEips --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.limit
    integer    每页显示个数，范围为1-1024
  data.offset
    integer    偏移量：指定返回记录的开始位置，必须为数字，取值范围为大于或等于0，默认0
  data.total
    integer    查询获得EIP列表总数
  data.records.[N].id
    string    弹性公网ID
  data.records.[N].public_ip
    string    弹性公网IP
  data.records.[N].status
    integer    EIP防护状态，0表示防护中，1表示未防护
  data.records.[N].public_ipv6
    string    弹性公网IP,IPV6类型
  data.records.[N].enterprise_project_id
    string    Eip所在账户企业项目id
  data.records.[N].device_id
    string    EIP绑定设备（如ecs，nat）id
  data.records.[N].device_name
    string    EIP绑定设备（如ecs，nat）名称
  data.records.[N].device_owner
    string    EIP绑定设备（如ecs，nat）拥有者
  data.records.[N].associate_instance_type
    string    **参数解释**：
    关联实例类型
    **约束限制**：
    不涉及
    **取值范围**：
    PORT：IPV4云服务器
    NATGW：NAT网关
    ELB： 负载均衡器
    VPN： 虚拟专用网络
    EVPN： 虚拟专用网络
    IPV6_PORT：IPV6云服务器
    **默认取值**：
    不涉及
  data.records.[N].fw_instance_name
    string    防火墙名称
  data.records.[N].fw_instance_id
    string    防火墙实例id，创建云防火墙后用于标志防火墙由系统自动生成的标志id，可通过调用[查询防火墙实例接口](ListFirewallDetail.xml)。
  data.records.[N].fw_enterprise_project_id
    string    Eip绑定的防火墙企业项目id
  data.records.[N].object_id
    string    防护对象id，是创建云防火墙后用于区分互联网边界防护和VPC边界防护的标志id，可通过调用[查询防火墙实例接口](ListFirewallDetail.xml)获得，通过返回值中的data.records.protect_objects.object_id（.表示各对象之间层级的区分）获得，type为0时，object_id为互联网边界防护对象ID，type为1时，object_id为VPC边界防护对象ID。此处仅取type为0的防护对象id，可通过data.records.protect_objects.type（.表示各对象之间层级的区分）获得。
  data.records.[N].tags
    string    标签列表
  data.records.[N].domain_id
    string    EIP所属用户id，可通过[获取账号、IAM用户、项目、用户组、区域、委托的名称和ID](cfw_02_0030.xml)获取。
  data.records.[N].fw_domain_id
    string    防火墙所属用户，可通过[获取账号、IAM用户、项目、用户组、区域、委托的名称和ID](cfw_02_0030.xml)获取。
  data.records.[N].bypass_status
    integer    bypass状态，0: 未bypass, 1: 已bypass, 2: 失败
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "limit": 200,
    "offset": 0,
    "records": [
      {
        "associate_instance_type": "PORT",
        "bypass_status": 0,
        "device_id": "c87579ab-c76a-4afd-83ce-62e0f531f13e",
        "device_name": "test",
        "device_owner": "compute:test",
        "domain_id": "7d07807209524a4280266db9df63c4fa",
        "enterprise_project_id": "0",
        "fw_domain_id": "7d07807209524a4280266db9df63c4fa",
        "fw_enterprise_project_id": "default",
        "fw_instance_id": "546af3f8-88e9-47f2-a205-2346d7090925",
        "fw_instance_name": "test",
        "id": "465b34fe-e017-4831-a21c-9c6c753bb1f2",
        "object_id": "ae42418e-f077-41a0-9d3b-5b2f5ad9102b",
        "public_ip": "100.85.223.15",
        "status": 0,
        "tags": "combined_order_id=CBRCS23040615138M2KW912"
      }
    ],
    "total": 1
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CFW.00109004",
  "error_msg": "HTTP请求错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
