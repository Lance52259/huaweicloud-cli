# ShowResourceGroup

查询指定资源分组详情

- 云服务：CES（CES）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/resource-groups/{{group_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_id
    required    string    path    **参数解释**
    资源分组ID。
    **约束限制**
    不涉及
    **取值范围**
    以"rg"开头，后面跟着22个字母或数字
    **默认取值**
    不涉及
```

## 请求示例

```bash
hcloud CES ShowResourceGroup/v2 --cli-profile=profileName --project_id=value --group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  group_name
    string    **参数解释**
    资源分组的名称。
    **取值范围**
    只能为字母、数字、汉字、-或_，长度为[1,128]个字符。
  group_id
    string    **参数解释**：
    资源分组ID。
    **取值范围**：
    以rg开头，后跟22位由字母或数字组成的字符串。长度为[2,24]个字符。
  create_time
    string    **参数解释**：
    资源分组的创建时间
    **取值范围**：
    不涉及。
  update_time
    string    **参数解释**：
    资源分组的修改时间
    **取值范围**：
    不涉及。
  enterprise_project_id
    string    **参数解释**
    资源分组归属企业项目ID。
    **取值范围**
    由数字、字母和-组成，或者为0（默认企业项目ID）。
  type
    string    **参数解释**
    资源添加/匹配方式。
    **取值范围**
    枚举值。
    - EPS: 匹配企业项目
    - TAG: 匹配标签
    - NAME: 匹配实例名称
    - COMB: 组合匹配
    - Manual: 手动添加
  association_ep_ids.[N]
    array<string>    企业项目ID
  tags.[N].key
    string    **参数解释**
    TMS标签键规范
    **约束限制**
    不涉及
    **取值范围**
    长度为[1,128]个字符
    **默认取值**
    不涉及
  tags.[N].operator
    string    **参数解释**
    tag操作符，含义是标签key与value的关系
    **约束限制**
    不涉及
    **取值范围**
    - include: 表示包含
    - prefix: 表示前缀
    - suffix: 表示后缀
    - notInclude: 表示不包含
    - equal: 表示相等，当operator为equal，value为空字符串时表示为全部
    - all: 表示全部
    **默认取值**
    不涉及
  tags.[N].value
    string    **参数解释**
    TMS标签值规范
    **约束限制**
    不涉及
    **取值范围**
    长度为[0，255]个字符
    **默认取值**
    不涉及
  instances.[N].product_name
    string    **参数解释**
    云产品名称
    **约束限制**
    不涉及
    **取值范围**
    长度为[0,128]个字符
    **默认取值**
    不涉及
  instances.[N].logical_operator
    string    **参数解释**
    逻辑运算符
    **约束限制**
    不涉及
    **取值范围**
    - ALL: 所有条件匹配成功
    - ANY: 任意条件匹配成功
    **默认取值**
    不涉及
  instances.[N].instance_names.[N].resource_name
    string    **参数解释**
    资源名称条件值
    **约束限制**
    不涉及
    **取值范围**
    长度[0,128]个字符
    **默认取值**
    不涉及
  instances.[N].instance_names.[N].operator
    string    **参数解释**
    实例操作符，含义是真实资源的名称与资源名称条件值的运算关系。
    **约束限制**
    不涉及
    **取值范围**
    - include: 表示包含
    - prefix: 表示前缀
    - suffix: 表示后缀
    - notInclude: 表示不包含
    - equal: 表示相等
    - all: 表示全部
    **默认取值**
    不涉及
  instances.[N].instance_names.[N].resource_name_is_ignore_case
    boolean    **参数解释**
    资源名称忽略大小写
    **约束限制**
    不涉及
    **取值范围**
    - true: 名称忽略大小写
    - false: 名称不忽略大小写
    **默认取值**
    false
  comb_relation.logical_operator
    string    **参数解释**
    逻辑运算符。
    **约束限制**
    不涉及。
    **取值范围**
    - ALL: 所有条件匹配成功。
    - ANY: 任意条件匹配成功。
    **默认取值**
    不涉及。
  comb_relation.conditions.[N].enterprise_project_id
    string    **参数解释**
    企业项目ID
    **约束限制**
    不涉及
    **取值范围**
    由数字、字母和-组成，或者为0（默认企业项目ID）
    **默认取值**
    不涉及
  comb_relation.conditions.[N].instance_name.resource_name
    string    **参数解释**
    资源名称条件值
    **约束限制**
    不涉及
    **取值范围**
    长度[1,128]个字符
    **默认取值**
    不涉及
  comb_relation.conditions.[N].instance_name.operator
    string    **参数解释**
    实例操作符，含义是真实资源的名称与资源名称条件值的运算关系。
    **约束限制**
    不涉及
    **取值范围**
    - include: 表示包含
    - prefix: 表示前缀
    - suffix: 表示后缀
    - notInclude: 表示不包含
    - equal: 表示相等
    **默认取值**
    不涉及
  comb_relation.conditions.[N].instance_name.resource_name_is_ignore_case
    boolean    **参数解释**
    资源名称忽略大小写
    **约束限制**
    不涉及
    **取值范围**
    - true: 名称忽略大小写
    - false: 名称不忽略大小写
    **默认取值**
    false
  comb_relation.conditions.[N].tag.key
    string    **参数解释**
    TMS标签键规范
    **约束限制**
    不涉及
    **取值范围**
    长度为[1,128]个字符
    **默认取值**
    不涉及
  comb_relation.conditions.[N].tag.operator
    string    **参数解释**
    tag操作符，含义是标签key与value的关系
    **约束限制**
    不涉及
    **取值范围**
    - include: 表示包含
    - prefix: 表示前缀
    - suffix: 表示后缀
    - notInclude: 表示不包含
    - equal: 表示相等，当operator为equal，value为空字符串时表示为全部
    - all: 表示全部
    **默认取值**
    不涉及
  comb_relation.conditions.[N].tag.value
    string    **参数解释**
    TMS标签值规范
    **约束限制**
    不涉及
    **取值范围**
    长度为[0，255]个字符
    **默认取值**
    不涉及
  related_ep_ids.[N]
    array<string>    **参数解释**：
    企业项目ID。如何查询企业项目ID，请参考[[获取项目ID](https://support.huaweicloud.com/api-ces/ces_03_0057.html)](tag:hc)[[获取项目ID](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0057.html)](tag:hk)[[获取项目ID](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0057.html)](tag:hws_eu)[[获取项目ID](ces_03_0057.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。
    **取值范围**：
    长度为0或者32个字符。
  enterprise_project_id_and_tags.[N].enterprise_project_id
    string    **参数解释**
    企业项目ID
    **约束限制**
    不涉及
    **取值范围**
    由字母、数字、_和-组成，长度为[1,128]个字符
    **默认取值**
    不涉及
  enterprise_project_id_and_tags.[N].tag.key
    string    **参数解释**
    TMS标签键规范
    **约束限制**
    不涉及
    **取值范围**
    长度为[1,128]个字符
    **默认取值**
    不涉及
  enterprise_project_id_and_tags.[N].tag.operator
    string    **参数解释**
    tag操作符，含义是标签key与value的关系
    **约束限制**
    不涉及
    **取值范围**
    - include: 表示包含
    - prefix: 表示前缀
    - suffix: 表示后缀
    - notInclude: 表示不包含
    - equal: 表示相等，当operator为equal，value为空字符串时表示为全部
    - all: 表示全部
    **默认取值**
    不涉及
  enterprise_project_id_and_tags.[N].tag.value
    string    **参数解释**
    TMS标签值规范
    **约束限制**
    不涉及
    **取值范围**
    长度为[0，255]个字符
    **默认取值**
    不涉及
  status
    string    **参数解释**
    指标告警状态。
    **取值范围**
    枚举值。
    - health: 表示无告警
    - unhealthy: 表示告警中
    - no_alarm_rule: 表示未设置告警规则
  event_status
    string    **参数解释**
    事件告警状态。
    **取值范围**
    枚举值。
    - health: 表示无告警
    - unhealthy: 表示告警中
    - no_alarm_rule: 表示未设置告警规则
  resource_statistics.unhealthy
    integer    **参数解释**
    告警中的资源数。
    **取值范围**
    0-9999999
  resource_statistics.total
    integer    **参数解释**
    资源总数。
    **取值范围**
    0-9999999
  resource_statistics.event_unhealthy
    integer    **参数解释**
    已触发的资源数。
    **取值范围**
    0-9999999
  resource_statistics.namespaces
    integer    **参数解释**
    资源类型数。
    **取值范围**
    0-9999999
  resource_level
    string    **参数解释**
    资源等级。
    **取值范围**
    枚举值。
    - product: 云产品
    - dimension: 子维度
  product_names
    string    **参数解释**
    创建资源层级为云产品时的云产品名称，一般由"服务命名空间,服务首层维度名称"组成，如"SYS.ECS,instance_id"。多个云产品则用“;”隔开，如"SERVICE.BMS,instance_id;SYS.ECS,instance_id"。
    **取值范围**
    长度[0,10240]个字符
  ep_resource_statistics.[N].extend_relation_id
    string    **参数解释**
    企业项目ID。
    **取值范围**
    长度[0,64]个字符.
  ep_resource_statistics.[N].unhealthy
    integer    **参数解释**
    告警中的资源数。
    **取值范围**
    0-9999999
  ep_resource_statistics.[N].total
    integer    **参数解释**
    资源总数。
    **取值范围**
    0-9999999
  ep_resource_statistics.[N].event_unhealthy
    integer    **参数解释**
    已触发的资源数。
    **取值范围**
    0-9999999
  ep_resource_statistics.[N].namespaces
    integer    **参数解释**
    资源类型数。
    **取值范围**
    0-9999999
  association_alarm_templates.[N].template_id
    string    **参数解释**
    告警模板ID。
    **取值范围**
    以at开头，后跟字母、数字，长度在[2,64]区间内。
  association_alarm_templates.[N].template_name
    string    **参数解释**
    告警模板名称。
    **取值范围**
    以字母或汉字开头，可包含字母、数字、汉字、_、-，长度在[1,128]区间内。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2006-01-02T15:04:05.000Z",
  "enterprise_project_id": "0",
  "group_id": "rg0123456789xxxx",
  "group_name": "band",
  "tags": [
    {
      "key": "Resource",
      "value": "VPC"
    },
    {
      "key": "Usage",
      "value": "Tmp"
    }
  ],
  "type": "TAG"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
