# ShowResourceGroup

根据资源分组ID查询资源分组下的资源。此接口已过时，建议使用v2接口 “[查询资源分组下指定服务类别特定维度的资源列表](ListResourceGroupsServicesResources.xml)”

- 云服务：CES（CES）
- 接口版本：v1
- 请求方式：`GET /V1.0/{{project_id}}/resource-groups/{{group_id}}`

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
  --dname
    optional    string    query    **参数解释**
    资源维度，如：弹性云服务器，则维度为instance_id，各服务资源的维度名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **约束限制**
    不涉及
    **取值范围**
    包含字母、数字、_、-、/、#、\或括号，长度为[1,131]个字符
    **默认取值**
    不涉及
  --limit
    optional    string    query    **参数解释**
    单次查询的条数限制
    **约束限制**
    不涉及
    **取值范围**
    [1,100]
    **默认取值**
    100
  --namespace
    optional    string    query    **参数解释**
    资源类型，即命名空间，如弹性云服务器的资源命名空间为：SYS.ECS；各服务命名空间请参阅[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。
    **约束限制**
    不涉及
    **取值范围**
    格式为service.item；service和item必须是字符串，必须以字母开头，只能包含0-9/a-z/A-Z/_。字符串的长度在 [3,32]个字符之间
    **默认取值**
    不涉及
  --start
    optional    string    query    **参数解释**
    分页起始值
    **约束限制**
    不涉及
    **取值范围**
    [0,9999999]
    **默认取值**
    0
  --status
    optional    string    query    **参数解释**
    资源分组健康状态
    **约束限制**
    不涉及
    **取值范围**
    - health: 表示无告警
    - unhealth: 表示告警中
    - no_alarm_rule: 表示未设置告警规则
    **默认取值**
    不涉及
```

## 请求示例

1. 执行 `hcloud CES ShowResourceGroup/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES ShowResourceGroup/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "group_id": "value",
    "project_id": "value"
  },
  "query": {
    "dname": "value",
    "limit": "value",
    "namespace": "value",
    "start": "value",
    "status": "value"
  }
}
```

```bash
hcloud CES ShowResourceGroup/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  group_name
    string    **参数解释**
    资源分组的名称
    **约束限制**
    不涉及
    **取值范围**
    只能为字母、数字、汉字、-或_，长度为[1,128]个字符
    **默认取值**
    不涉及
  group_id
    string    **参数解释**：
    资源分组ID    
    **约束限制**：
    不涉及。 
    **取值范围**：
    以rg开头，后跟22位由字母或数字组成的字符串。长度为[2,24]个字符。      
    **默认取值**：
    不涉及。
  resources.[N].namespace
    string    **参数解释**
    资源类型。即命名空间，如弹性云服务器的资源命名空间为：SYS.ECS；各服务命名空间请参阅[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。
    **约束限制**
    不涉及
    **取值范围**
    格式为service.item；service和item必须是字符串，必须以字母开头，只能包含0-9/a-z/A-Z/_。
    **默认取值**
    不涉及
  resources.[N].dimensions.[N].name
    string    **参数解释**
    资源维度，如：弹性云服务器，则维度为instance_id；目前最大支持4个维度，各服务资源的维度名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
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
  resources.[N].status
    string    **参数解释**
    资源分组健康状态
    **约束限制**
    不涉及
    **取值范围**
    - health: 表示无告警
    - unhealth: 表示告警中
    - no_alarm_rule: 表示未设置告警规则
    **默认取值**
    不涉及
  resources.[N].event_type
    integer    **参数解释**
    事件类型。已废弃。
    **取值范围**：
    不涉及。
  status
    string    **参数解释**
    资源分组健康状态
    **约束限制**
    不涉及
    **取值范围**
    - health: 表示无告警
    - unhealth: 表示告警中
    - no_alarm_rule: 表示未设置告警规则
    **默认取值**
    不涉及
  create_time
    integer    **参数解释**：
    资源分组的创建时间，UNIX时间戳，单位毫秒；如：1603819753000。    
    **约束限制**：
    不涉及。 
    **取值范围**：
    在[1,9223372036854775807]区间内
    **默认取值**：
    不涉及。
  meta_data.count
    integer    **参数解释**：
    当前返回结果条数。   
    **约束限制**：
    不涉及。 
    **取值范围**：
    在[0,2147483647]区间内
    **默认取值**：
    不涉及。
  meta_data.total
    integer    **参数解释**：
    总条数。   
    **约束限制**：
    不涉及。 
    **取值范围**：
    在[0,2147483647]区间内
    **默认取值**：
    不涉及。
  meta_data.marker
    string    **参数解释**：
    下一个开始的标记，用于分页。   
    **约束限制**：
    不涉及。 
    **取值范围**：
    长度为[1,9999]个数字
    **默认取值**：
    不涉及。
  enterprise_project_id
    string    **参数解释**：
    创建资源分组时关联的企业项目，默认值为0，表示企业项目为default。    
    **约束限制**：
    不涉及。 
    **取值范围**：
    由数字、字母和-组成，或者为0（默认企业项目ID）。
    **默认取值**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": 1604476378000,
  "enterprise_project_id": "0",
  "group_id": "rg16044763786104XvXvl00a",
  "group_name": "ResourceGroup-Test-01",
  "meta_data": {
    "count": 0,
    "marker": "",
    "total": 2
  },
  "resources": [
    {
      "dimensions": [
        {
          "name": "instance_id",
          "value": "6cffb0bd-fd37-400f-ae6f-8f4be021ff7e"
        }
      ],
      "event_type": 0,
      "namespace": "SYS.ECS",
      "status": "health"
    },
    {
      "dimensions": [
        {
          "name": "instance_id",
          "value": "e37d6238-9dd3-4720-abcc-eb9f8fb08ca0"
        }
      ],
      "event_type": 0,
      "namespace": "SYS.ECS",
      "status": "health"
    }
  ],
  "status": "health"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
