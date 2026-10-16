# ListIpsRules

获取IPS规则列表

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/ips-rule`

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
    required    string    query    防护对象ID，是创建云防火墙后用于区分互联网边界防护和VPC边界防护的标志id，可通过调用[查询防火墙实例接口](ListFirewallDetail.xml)获得，通过返回值中的data.records.protect_objects.object_id（.表示各对象之间层级的区分）获得，type为0时，object_id为互联网边界防护对象ID，type为1时，object_id为VPC边界防护对象ID。此处仅取type为0的防护对象id，可通过data.records.protect_objects.type（.表示各对象之间层级的区分）获得。
  --offset
    required    integer    query    偏移量：指定返回记录的开始位置，必须为数字，取值范围为大于或等于0，默认0
  --affected_application_like
    optional    integer    query    受影响对象查询关键字，可包含如下：Others、Sun、Apache、IBM、VMware、WordPress、Adobe、Oracle、Google Chrome等
  --create_time
    optional    integer    query    IPS规则创建的年份
  --enterprise_project_id
    optional    string    query    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取，用户未开启企业项目时为0
  --fw_instance_id
    optional    string    query    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
  --ips_cve_like
    optional    integer    query    cve id查询关键字，cve id为cve漏洞库中存储的漏洞id
  --ips_group
    optional    integer    query    IPS组，使用IPS规则拦截模式区分，包含，0：观察模式，1：严格模式，2：中等模式，3：宽松模式
  --ips_id
    optional    string    query    IPS规则id
  --ips_level
    optional    integer    query    IPS严重等级，包含CRITICAL、HIGH、MEDIUM、LOW
  --ips_name_like
    optional    string    query    IPS规则名称查询关键字
  --ips_rules_type_like
    optional    integer    query    IPS规则类型，包括漏洞扫描、黑客工具、特洛伊木马等
  --ips_status
    optional    string    query    IPS规则状态，包含观察：OBSERVE、拦截：ENABLE、禁用：CLOSE、恢复默认：DEFAULT、全局恢复默认：ALL_DEFAULT
  --is_updated_ips_rule_queried
    optional    boolean    query    是否查询虚拟补丁相对基础防御更新规则，是表示true,否表示false
```

## 请求示例

1. 执行 `hcloud CFW ListIpsRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ListIpsRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "affected_application_like": 1,
    "create_time": 1,
    "enterprise_project_id": "value",
    "fw_instance_id": "value",
    "ips_cve_like": 1,
    "ips_group": 1,
    "ips_id": "value",
    "ips_level": 1,
    "ips_name_like": "value",
    "ips_rules_type_like": 1,
    "ips_status": "value",
    "is_updated_ips_rule_queried": true,
    "limit": 1,
    "object_id": "value",
    "offset": 1
  }
}
```

```bash
hcloud CFW ListIpsRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.fw_instance_id
    string    防火墙ID
  data.limit
    integer    每页显示个数，范围为1-1024
  data.object_id
    string    防护对象id
  data.offset
    integer    偏移量：指定返回记录的开始位置，必须为数字，取值范围为大于或等于0，默认0
  data.records.[N].affected_application
    string    受影响对象，可包含如下：Others、Sun、Apache、IBM、VMware、WordPress、Adobe、Oracle、Google Chrome等
  data.records.[N].create_time
    string    ips规则创建的年份
  data.records.[N].default_status
    string    默认状态
  data.records.[N].ips_cve
    string    cve id
  data.records.[N].ips_group
    string    ips组，使用ips规则拦截模式区分，包含，0：观察模式，1：严格模式，2：中等模式，3：宽松模式
  data.records.[N].ips_id
    string    ips规则id
  data.records.[N].ips_level
    string    ips严重等级，	
    ips严重等级，包含CRITICAL、HIGH、MEDIUM、LOW
  data.records.[N].ips_name
    string    ips规则名称
  data.records.[N].ips_rules_type
    string    ips规则类型，包括漏洞扫描、黑客工具、特洛伊木马等
  data.records.[N].ips_status
    string    ips规则状态，包含观察：OBSERVE、拦截：ENABLE、禁用：CLOSE、恢复默认：DEFAULT、全局恢复默认：ALL_DEFAULT
  data.total
    integer    查询ips规则总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "fw_instance_id": "e743cfaf-8164-4807-aa13-d893d83313cf",
    "limit": 1000,
    "offset": 1,
    "records": [
      {
        "affected_application": "Others",
        "create_time": "2015",
        "default_status": "CLOSE",
        "ips_group": "STRICTLY",
        "ips_id": "340710",
        "ips_level": "MEDIUM",
        "ips_name": "WEBC2-QBP登录响应1 - 嵌入式CnC APT1相关",
        "ips_rules_type": "特洛伊木马",
        "ips_status": "CLOSE"
      },
      {
        "affected_application": "Others",
        "create_time": "2015",
        "default_status": "CLOSE",
        "ips_group": "STRICTLY",
        "ips_id": "340922",
        "ips_level": "MEDIUM",
        "ips_name": "Win32/Fujacks活动",
        "ips_rules_type": "特洛伊木马",
        "ips_status": "CLOSE"
      }
    ],
    "total": 2
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
