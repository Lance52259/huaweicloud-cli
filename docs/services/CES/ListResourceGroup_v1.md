# ListResourceGroup

查询所创建的所有资源分组。

- 云服务：CES（CES）
- 接口版本：v1
- 请求方式：`GET /V1.0/{{project_id}}/resource-groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_id
    optional    string    query    **参数解释**
    资源分组ID。
    **约束限制**
    不涉及。
    **取值范围**
    以"rg"开头，后面跟着22个字母或数字。
    **默认取值**
    不涉及。
  --group_name
    optional    string    query    **参数解释**
    资源分组名称。
    **约束限制**
    不涉及。
    **取值范围**
    包含字母、数字、_、-或汉字，长度为[1,128]个字符。
    **默认取值**
    不涉及。
  --limit
    optional    integer    query    **参数解释**
    单次查询的条数限制。
    **约束限制**
    不涉及。
    **取值范围**
    在[1,100]区间内。
    **默认取值**
    100
  --start
    optional    integer    query    **参数解释**
    分页起始值。
    **约束限制**
    不涉及。
    **取值范围**
    在[0,9999999]区间内。
    **默认取值**
    0
  --status
    optional    string    query    **参数解释**
    资源分组健康状态。
    **约束限制**
    不涉及。
    **取值范围**
    - health: 表示无告警
    - unhealth: 表示告警中
    - no_alarm_rule: 表示未设置告警规则
    **默认取值**
    不涉及。
```

## 请求示例

1. 执行 `hcloud CES ListResourceGroup/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES ListResourceGroup/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "group_id": "value",
    "group_name": "value",
    "limit": 1,
    "start": 1,
    "status": "value"
  }
}
```

```bash
hcloud CES ListResourceGroup/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resource_groups.[N].group_name
    string    **参数解释**
    资源分组名称。
    **取值范围**
    包含字母、数字、_、-或汉字，长度为[1,128]个字符。
  resource_groups.[N].type
    string    **参数解释**
    资源添加/匹配方式。
    **取值范围**
    取值只能为EPS（匹配企业项目），TAG（匹配标签），NAME（匹配实例名称），COMB（组合匹配），Manual/空值（手动添加）。
  resource_groups.[N].relation_ids.[N]
    array<string>    **参数解释**
    企业项目ID。
    **取值范围**
    由数字、字母和-组成，或者为0（默认企业项目ID）。
  resource_groups.[N].group_id
    string    **参数解释**：
    资源分组ID。 
    **取值范围**：
    以rg开头，后跟22位由字母或数字组成的字符串。长度为[2,24]个字符。
  resource_groups.[N].create_time
    integer    **参数解释**
    资源分组的创建时间，UNIX时间戳，单位毫秒；如：1603819753000。
    **取值范围**
    在[0,9223372036854775807]区间内
  resource_groups.[N].instance_statistics.unhealth
    integer    **参数解释**：
    该资源分组中当前处在告警状态的资源个数。 
    **取值范围**：
    在[0,2147483647]区间内。
  resource_groups.[N].instance_statistics.total
    integer    **参数解释**：
    该资源分组中资源的总个数。 
    **取值范围**：
    在[0,2147483647]区间内。
  resource_groups.[N].instance_statistics.type_statistics
    integer    **参数解释**：
    该资源分组中选择的资源类型个数，如资源分组添加了弹性云服务、弹性公网IP和带宽则值为2。
    **取值范围**：
    在[0,2147483647]区间内。
  resource_groups.[N].status
    string    **参数解释**
    资源分组健康状态
    **取值范围**
    - health: 表示无告警
    - unhealth: 表示告警中
    - no_alarm_rule: 表示未设置告警规则
  resource_groups.[N].enterprise_project_id
    string    **参数解释**
    资源分组归属企业项目ID。
    **取值范围**
    由数字、字母和-组成，或者为0（默认企业项目ID）。
  resource_groups.[N].resources.[N].relation_id
    string    **参数解释**：
    告警规则的ID或者资源分组ID。
    **取值范围**：
    不涉及
  resource_groups.[N].resources.[N].namespace
    string    **参数解释**：
    服务指标命名空间。
    **取值范围**：
    不涉及
  resource_groups.[N].resources.[N].dimensions.[N].name
    string    **参数解释**：
    监控维度名称，如ECS的维度为instance_id。各服务资源的维度名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **取值范围**：
    以字母开头，只能包含字母、数字、“_”、“-”。长度[1,32]个字符。
  resource_groups.[N].resources.[N].dimensions.[N].value
    string    **参数解释**：
    监控维度取值，例如ECS的ID。
    **取值范围**：
    长度为[0,256]个字符。
  resource_groups.[N].resources.[N].status
    string    **参数解释**
    资源健康状态
    **取值范围**
    - health: 表示无告警
    - unhealth: 表示告警中
    - no_alarm_rule: 表示未设置告警规则
  meta_data.total
    integer    **参数解释**：
    总条数。
    **取值范围**：
    在[0,2147483647]区间内。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "meta_data": {
    "total": 5
  },
  "resource_groups": [
    {
      "create_time": 1606374365000,
      "enterprise_project_id": "0",
      "group_id": "rg16063743652226ew93e64p",
      "group_name": "ResourceGroup-Test01",
      "instance_statistics": {
        "total": 10,
        "type_statistics": 1,
        "unhealth": 2
      },
      "relation_ids": [
        "0"
      ],
      "resources": [],
      "status": "unhealth",
      "type": "TAG"
    },
    {
      "create_time": 1606327955000,
      "enterprise_project_id": "0",
      "group_id": "rg1606327955657LRj1lrE4y",
      "group_name": "RS",
      "instance_statistics": {
        "total": 2,
        "type_statistics": 1,
        "unhealth": 0
      },
      "relation_ids": [
        "0"
      ],
      "resources": [],
      "status": "no_alarm_rule",
      "type": "TAG"
    },
    {
      "create_time": 1606327947000,
      "enterprise_project_id": "0",
      "group_id": "rg1606327947514v9OWqAD3N",
      "group_name": "RS",
      "instance_statistics": {
        "total": 2,
        "type_statistics": 1,
        "unhealth": 0
      },
      "relation_ids": [
        "0"
      ],
      "resources": [],
      "status": "no_alarm_rule",
      "type": "TAG"
    },
    {
      "create_time": 1606327946000,
      "enterprise_project_id": "0",
      "group_id": "rg1606327946625PYogr059N",
      "group_name": "RS",
      "instance_statistics": {
        "total": 2,
        "type_statistics": 1,
        "unhealth": 0
      },
      "relation_ids": [
        "0"
      ],
      "resources": [],
      "status": "no_alarm_rule",
      "type": "TAG"
    },
    {
      "create_time": 1606325669000,
      "enterprise_project_id": "0",
      "group_id": "rg1606325669900Rk4eKkLMZ",
      "group_name": "ResourceGroupCorrect_2",
      "instance_statistics": {
        "total": 1,
        "type_statistics": 1,
        "unhealth": 0
      },
      "relation_ids": [
        "0"
      ],
      "resources": [],
      "status": "no_alarm_rule",
      "type": "TAG"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
