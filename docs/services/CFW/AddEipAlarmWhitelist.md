# AddEipAlarmWhitelist

添加EIP告警白名单

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eip/alarm-whitelist`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fw_instance_id
    required    string    body    **参数解释**：
    防火墙ID，用户创建防火墙实例后产生的唯一ID，配置后可区分不同防火墙，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --eip_infos.[N].eip_id
    optional    string    body    **参数解释**：
    弹性公网ID，可通过调用弹性IP列表查询获取，通过返回值中的data.records.id（.表示各对象之间层级的区分）获得
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --eip_infos.[N].fw_instance_id
    optional    string    body    **参数解释**：
    防火墙ID，用户创建防火墙实例后产生的唯一ID，配置后可区分不同防火墙，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --eip_infos.[N].object_id
    optional    string    body    **参数解释**：
    防护对象ID，是创建云防火墙后用于区分互联网边界防护和VPC边界防护的标志ID，可通过调用[查询防火墙实例接口](ListFirewallDetail.xml)获得，通过返回值中的data.records.protect_objects.object_id（.表示各对象之间层级的区分）获得，注意type为0的为互联网边界防护对象ID，type为1的为VPC边界防护对象ID。
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --eip_infos.[N].public_ip
    optional    string    body    **参数解释**：
    IPV4地址 
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及  
    **默认取值**：
    不涉及
  --eip_infos.[N].public_ipv6
    optional    string    body    **参数解释**：
    IPV6地址 
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及  
    **默认取值**：
    不涉及
  --eip_infos.[N].type
    optional    integer    body    **参数解释**：
    EIP白名单标志
    **约束限制**：
    不涉及
    **取值范围**：
    0表示是EIP白名单，1表示不是EIP白名单
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud CFW AddEipAlarmWhitelist --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW AddEipAlarmWhitelist --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "eip_infos": [
      {
        "eip_id": "value",
        "fw_instance_id": "value",
        "object_id": "value",
        "public_ip": "value",
        "public_ipv6": "value",
        "type": 1
      }
    ],
    "fw_instance_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CFW AddEipAlarmWhitelist --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.id
    string    **参数解释**：
    防火墙实例id
    **约束限制**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "id": "0cf6f7a8-a062-455c-a5ac-1f2af9272af6"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CFW.00200003",
  "error_msg": "参数错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
