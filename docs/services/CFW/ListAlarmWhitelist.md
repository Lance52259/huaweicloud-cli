# ListAlarmWhitelist

查看EIP告警白名单

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eip/alarm-whitelist/{{fw_instance_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fw_instance_id
    required    string    path    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
  --limit
    required    integer    query    每页显示个数，范围为1-1024
  --offset
    required    integer    query    偏移量：指定返回记录的开始位置，必须为数字，取值范围为大于或等于0，默认0
  --enterprise_project_id
    optional    string    query    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取，用户未开启企业项目时为0
  --ip_address
    optional    string    query    IP地址
```

## 请求示例

1. 执行 `hcloud CFW ListAlarmWhitelist --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ListAlarmWhitelist --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "fw_instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "ip_address": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud CFW ListAlarmWhitelist --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.list.[N].eip_id
    string    **参数解释**：
    弹性公网ID，可通过调用弹性IP列表查询获取，通过返回值中的data.records.id（.表示各对象之间层级的区分）获得
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  data.list.[N].fw_instance_id
    string    **参数解释**：
    防火墙ID，用户创建防火墙实例后产生的唯一ID，配置后可区分不同防火墙，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  data.list.[N].object_id
    string    **参数解释**：
    防护对象ID，是创建云防火墙后用于区分互联网边界防护和VPC边界防护的标志ID，可通过调用[查询防火墙实例接口](ListFirewallDetail.xml)获得，通过返回值中的data.records.protect_objects.object_id（.表示各对象之间层级的区分）获得，注意type为0的为互联网边界防护对象ID，type为1的为VPC边界防护对象ID。
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  data.list.[N].public_ip
    string    **参数解释**：
    IPV4地址 
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及  
    **默认取值**：
    不涉及
  data.list.[N].public_ipv6
    string    **参数解释**：
    IPV6地址 
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及  
    **默认取值**：
    不涉及
  data.list.[N].type
    integer    **参数解释**：
    EIP白名单标志
    **约束限制**：
    不涉及
    **取值范围**：
    0表示是EIP白名单，1表示不是EIP白名单
    **默认取值**：
    不涉及
  data.pages
    integer    目前页数
  data.size
    integer    每页个数
  data.total
        总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "list": [
      {
        "device_name": "client_ipv6",
        "eip_id": "a40f3306-b7f3-428b-afe7-5ae1e7a5c594",
        "object_id": "",
        "public_ip": "100.100.100.100",
        "type": 1
      },
      {
        "device_name": "ecs-172",
        "eip_id": "5e9c7249-2c05-4c0e-a9ed-192af2c1d129",
        "fw_instance_id": "e743cfaf-8164-4807-aa13-d893d83313cf",
        "object_id": "1b90f031-0c7b-4f25-95e2-b6d9940d269e",
        "public_ip": "100.200.200.200",
        "type": 0
      }
    ],
    "pages": 1,
    "size": 2,
    "total": 2
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
