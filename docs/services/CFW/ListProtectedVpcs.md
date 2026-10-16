# ListProtectedVpcs

查询防护vpc信息

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/vpcs/protection`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --object_id
    required    string    query    **参数解释**：
    防护对象id，是创建云防火墙后用于区分互联网边界防护和VPC边界防护的标志id，可通过调用[查询防火墙实例接口](ListFirewallDetail.xml)获得，通过返回值中的data.records.protect_objects.object_id（.表示各对象之间层级的区分）获得
    **约束限制**：
    type为0时，object_id为互联网边界防护对象ID，type为1时，object_id为VPC边界防护对象ID。此处仅取type为1的防护对象id，可通过data.records.protect_objects.type（.表示各对象之间层级的区分）获得。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释**：
    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取
    **约束限制**：
    用户未开启企业项目时为0
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --fw_instance_id
    optional    string    query    **参数解释**：
    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 请求示例

```bash
hcloud CFW ListProtectedVpcs --cli-profile=profileName --project_id=value --object_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.total
    integer    **参数解释**：
    总防护VPC数
    **取值范围**：
    不涉及
  data.self_total
    integer    **参数解释**：
    防火墙东西向防护可进行跨账号防护VPC，self_total表示本项目防护VPC总数。
    **取值范围**：
    不涉及
  data.other_total
    integer    **参数解释**：
    防火墙东西向防护可进行跨账号防护VPC，other_total表示其他项目防护VPC数
    **取值范围**：
    不涉及
  data.protect_vpcs.[N].vpc_id
    string    **参数解释**：
    东西向防护添加的防护VPC的ID
    **取值范围**：
    不涉及
  data.self_protect_vpcs.[N].vpc_id
    string    **参数解释**：
    东西向防护添加的防护VPC的ID
    **取值范围**：
    不涉及
  data.other_protect_vpcs.[N].vpc_id
    string    **参数解释**：
    东西向防护添加的防护VPC的ID
    **取值范围**：
    不涉及
  data.total_assets
    integer    **参数解释**：
    租户的所有VPC资产数量
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "other_protect_vpcs": [],
    "other_total": 0,
    "protect_vpcs": [],
    "self_protect_vpcs": [],
    "self_total": 0,
    "total": 0,
    "total_assets": 5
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
