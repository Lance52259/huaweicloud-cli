# ListAdvancedIpsRules

查询频率IPS规则信息

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/advanced-ips-rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --object_id
    required    string    query    防护对象ID，是创建云防火墙后用于区分互联网边界防护和VPC边界防护的标志id，可通过调用[查询防火墙实例接口](ListFirewallDetail.xml)获得，通过返回值中的data.records.protect_objects.object_id（.表示各对象之间层级的区分）获得，type为0时，object_id为互联网边界防护对象ID，type为1时，object_id为VPC边界防护对象ID。此处仅取type为1的防护对象id，可通过data.records.protect_objects.type（.表示各对象之间层级的区分）获得。
  --enterprise_project_id
    optional    string    query    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取，用户未开启企业项目时为0
```

## 请求示例

```bash
hcloud CFW ListAdvancedIpsRules --cli-profile=profileName --project_id=value --object_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.advanced_ips_rules.[N].action
    integer    动作：0表示仅记录日志、1表示拦截session、2表示拦截ip
  data.advanced_ips_rules.[N].ips_rule_id
    string    频率ips规则id
  data.advanced_ips_rules.[N].ips_rule_type
    integer    ips规则类型：0表示敏感目录扫描、1表示反弹shell
  data.advanced_ips_rules.[N].param
    string    频率ips定义JSON字符串
  data.advanced_ips_rules.[N].status
    integer    频率ips规则状态，0表示关闭，1表示开启
  data.total
    integer    频率ips规则总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "advanced_ips_rules": [
      {
        "action": 0,
        "ips_rule_id": "7d453586-524f-4a1d-a827-34d80389378f",
        "ips_rule_type": 0,
        "param": "{\"mode\":0}",
        "status": 1
      },
      {
        "action": 0,
        "ips_rule_id": "ed184f33-b4e2-4c42-9562-313563e60b7c",
        "ips_rule_type": 1,
        "param": "{\"threshold\":10}",
        "status": 1
      }
    ],
    "total": 2
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
