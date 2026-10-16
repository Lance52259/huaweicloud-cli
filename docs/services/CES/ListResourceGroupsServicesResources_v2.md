# ListResourceGroupsServicesResources

查询资源分组下指定服务类别特定维度的资源列表

- 云服务：CES（CES）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/resource-groups/{{group_id}}/services/{{service}}/resources`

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
  --service
    required    string    path    **参数解释**
    服务类别，如SYS.ECS
    **约束限制**
    不涉及
    **取值范围**
    格式为service.item；service和item必须是字符串，必须以字母开头，只能包含0-9/a-z/A-Z/_。字符串的长度在 [3,32]个字符之间
    **默认取值**
    不涉及
  --dim_name
    optional    string    query    **参数解释**：
    资源维度。
    **约束限制**：
    不涉及。
    **取值范围**：
    多维度用","分隔，只能包含0-9、a-z、A-Z、_、-、#、/、(、)，每个维度的最大长度为32。字符串总长度最小为1，最大为131。
    **默认取值**：
    不涉及。
  --dim_value
    optional    string    query    **参数解释**：
    资源维度值，不支持模糊匹配，但是多维度资源可以只指定一个维度值
    **约束限制**：
    不涉及。 
    **取值范围**：
    字符串长度范围[1,1027]
    **默认取值**：
    不涉及。
  --event_status
    optional    string    query    **参数解释**
    按事件告警状态信息进行过滤。
    **约束限制**：
    不涉及。
    **取值范围**
    枚举值。
    - health: 已设置事件告警规则且无事件告警触发的资源
    - unhealthy: 已设置事件告警规则且有事件告警触发的资源
    - no_alarm_rule: 未设置事件告警规则的资源
    **默认取值**：
    不涉及。
  --extend_relation_id
    optional    string    query    **参数解释**
    企业项目ID。
    **约束限制**
    不涉及。
    **取值范围**
    由数字、字母和-组成，字符串长度范围[1,128]
    **默认取值**
    不涉及。
  --limit
    optional    string    query    **参数解释**：
    分页大小。
    **约束限制**：
    不涉及。
    **取值范围**：
    大小为1-100。
    **默认取值**：
    不涉及。
  --offset
    optional    integer    query    **参数解释**：
    分页偏移量
    **约束限制**：
    不涉及
    **取值范围**：
    整数，[0,10000]
    **默认取值**：
    0
  --product_name
    optional    string    query    **参数解释**：
    资源所属的云产品名称，一般由"服务命名空间,服务首层维度名称"组成，如"SYS.ECS,instance_id"。
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[0,128]个字符。       
    **默认取值**：
    不涉及。
  --resource_name
    optional    string    query    **参数解释**
    资源名称
    **约束限制**
    不涉及
    **取值范围**
    长度[1,128]个字符
    **默认取值**
    不涉及
  --status
    optional    string    query    **参数解释**
    告警规则按状态信息进行过滤。
    **约束限制**：
    不涉及。
    **取值范围**
    枚举值。
    - health: 已设置告警规则且无告警触发的资源
    - unhealthy: 已设置告警规则且有告警触发的资源
    - no_alarm_rule: 未设置告警规则的资源
    **默认取值**：
    不涉及。
  --tag
    optional    string    query    **参数解释**：
    资源的标签信息，格式："[key]":"[value]"，样例参考："ssss":"1111"
    **约束限制**：
    不涉及。 
    **取值范围**：
    字符串长度范围[0,500]
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud CES ListResourceGroupsServicesResources/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES ListResourceGroupsServicesResources/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "group_id": "value",
    "project_id": "value",
    "service": "value"
  },
  "query": {
    "dim_name": "value",
    "dim_value": "value",
    "event_status": "value",
    "extend_relation_id": "value",
    "limit": "value",
    "offset": 1,
    "product_name": "value",
    "resource_name": "value",
    "status": "value",
    "tag": "value"
  }
}
```

```bash
hcloud CES ListResourceGroupsServicesResources/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    **参数解释**
    资源总数。
    **取值范围**
    0-10000
  resources.[N].status
    string    **参数解释**
    按事件告警状态信息进行过滤。
    **取值范围**
    枚举值。
    - health: 表示无告警
    - unhealthy: 表示告警中
    - no_alarm_rule: 表示未设置告警规则
  resources.[N].dimensions.[N].name
    string    **参数解释**
    资源维度名称，如：弹性云服务器，则维度为instance_id；各服务资源的维度名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **约束限制**
    不涉及
    **取值范围**
    由字母开头，后面可以包含字母、数字、_或-，长度为[1,32]个字符
    **默认取值**
    不涉及
  resources.[N].dimensions.[N].value
    string    **参数解释**
    资源维度值，为资源的实例ID，如：4270ff17-aba3-4138-89fa-820594c39755。
    **约束限制**
    不涉及
    **取值范围**
    长度为[1,256]个字符
    **默认取值**
    不涉及
  resources.[N].tags
    string    **参数解释**
    资源的tag信息,格式为key/value的json字符串,样例为"{\"sss\":\"aaa\"}"。
    **取值范围**
    枚举值。
    字符串长度[0, 10240]
  resources.[N].enterprise_project_id
    string    **参数解释**
    企业项目ID。
    **取值范围**
    由数字、字母和-组成，字符串长度范围[1,128]
  resources.[N].event_status
    string    **参数解释**
    按事件告警状态信息进行过滤。
    **取值范围**
    枚举值。
    - health: 表示无告警
    - unhealthy: 表示告警中
    - no_alarm_rule: 表示未设置告警规则
  resources.[N].resource_name
    string    **参数解释**
    资源名称
    **取值范围**
    长度[0,128]个字符
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1000,
  "resources": [
    {
      "dimensions": [
        {
          "name": "instance_id",
          "value": "4270ff17-aba3-4138-89fa-820594c39755"
        }
      ],
      "status": "health"
    }
  ]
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
