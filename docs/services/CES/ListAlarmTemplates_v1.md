# ListAlarmTemplates

查询自定义告警模板列表

- 云服务：CES（CES）
- 接口版本：v1
- 请求方式：`GET /V1.0/{{project_id}}/alarm-template`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --alarmTemplateId
    optional    string    query    **参数解释**：
    自定义告警模板的ID，如：at1603330892378wkDm77y6B
    **约束限制**：
    不涉及
    **取值范围**：
    以at开头，后跟字母、数字，长度最长为64
    **默认取值**：
    不涉及
  --dname
    optional    string    query    **参数解释**：
    自定义告警模板选择的资源维度，如：弹性云服务器，则维度为instance_id，各服务资源的维度名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **约束限制**：
    不涉及
    **取值范围**：
    包含0-9/a-z/A-Z/_。字符串的长度必须在 1 到 131个字符之间。
    **默认取值**：
    不涉及
  --limit
    optional    string    query    **参数解释**：
    单次查询的条数限制，取值范围(0,100]，默认值为100， 用于限制结果数据条数。
    **约束限制**：
    不涉及
    **取值范围**：
    整数，最小值为1，最大值为100。
    **默认取值**：
    不涉及
  --namespace
    optional    string    query    **参数解释**：
    自定义告警模板选择的资源类型。即命名空间，如弹性云服务器的资源命名空间为：SYS.ECS；各服务命名空间请参阅[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。
    **约束限制**：
    不涉及
    **取值范围**：
    格式为service.item；service和item必须是字符串，必须以字母开头，只能包含0-9/a-z/A-Z/_。字符串的长度必须在 3 到 32个字符之间。
    **默认取值**：
    不涉及
  --start
    optional    string    query    **参数解释**：
    分页起始位置，值为告警模板的ID，如：at1603330892378wkDm77y6B。
    **约束限制**：
    不涉及
    **取值范围**：
    以at开头，后跟字母、数字，长度最长为64
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud CES ListAlarmTemplates/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES ListAlarmTemplates/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "alarmTemplateId": "value",
    "dname": "value",
    "limit": "value",
    "namespace": "value",
    "start": "value"
  }
}
```

```bash
hcloud CES ListAlarmTemplates/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  alarm_templates.[N].template_name
    string    **参数解释**：
    自定义告警模板名称
    **约束限制**：
    不涉及。
    **取值范围**：
    以字母或汉字开头，可包含字母、数字、汉字、_、-，长度为[1,256]个字符，如：alarmTemplate-Test01。
    **默认取值**：
    不涉及。
  alarm_templates.[N].template_description
    string    **参数解释**：
    自定义告警模板描述。   
    **约束限制**：
    不涉及。
    **取值范围**：
    长度范围[0,256]。         
    **默认取值**：
    空字符串。
  alarm_templates.[N].namespace
    string    **参数解释**
    创建自定义告警模板选择的资源类型，即服务命名空间，如：选择弹性云服务器，则命名空间为SYS.ECS；各服务命名空间请参阅[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。
    **约束限制**：
    不涉及
    **取值范围**：
    格式为service.item；service和item必须是字符串，必须以字母开头，只能包含0-9/a-z/A-Z/_。字符串的长度必须在 3 到 32个字符之间。
    **默认取值**：
    不涉及
  alarm_templates.[N].dimension_name
    string    **参数解释**
    资源类型对应的指标监控维度，选择弹性云服务器，则维度为云服务器，dimension_name值为instance_id；各服务资源的维度名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **约束限制**：
    不涉及
    **取值范围**：
    必须以字母开头，多维度用","分隔，只能包含0-9/a-z/A-Z/_/-，每个维度的最大长度为32。目前最大支持4个维度。字符串总最大长度为131。举例：单维度场景：instance_id；多维度场景：instance_id,disk       
    **默认取值**：
    不涉及
  alarm_templates.[N].template_items.[N].metric_name
    string    **参数解释**
    告警模板添加的监控指标，如弹性云服务器可添加的监控指标为cpu_util等；各服务资源的指标名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **约束限制**：
    不涉及
    **取值范围**：
    字符串长度在 1 到 64 之间。
    **默认取值**：
    不涉及
  alarm_templates.[N].template_items.[N].condition.comparison_operator
    string    **参数解释**：
    阈值符号。
    **约束限制**：
    指标告警可以使用的阈值符号有>、>=、<、<=、=、!=、cycle_decrease、cycle_increase、cycle_wave； 事件告警可以使用的阈值符号为>、>=、<、<=、=、!=。
    **取值范围**：
    支持的值为(>|<|>=|<=|=|!=|cycle_decrease|cycle_increase|cycle_wave);cycle_decrease为环比下降,cycle_increase为环比上升,cycle_wave为环比波动。
  alarm_templates.[N].template_items.[N].condition.count
    integer    **参数解释**：
    触发告警的连续发生次数。
    **约束限制**：
    不涉及。
    **取值范围**：
    整数，取值范围[1, 5]。
    **默认取值**：
    不涉及。
  alarm_templates.[N].template_items.[N].condition.filter
    string    **参数解释**：
    数据聚合的方式。
    **约束限制**：
    period为1（原始值）时，filter字段不生效，参数值默认为average。period大于1时filter才起作用。
    **取值范围**：
    支持 average、variance、min、max、sum。
    - average： 平均值
    - variance：方差
    - min：最小值
    - max：最大值
    - sum：求和
    **默认取值**：
    不涉及。
  alarm_templates.[N].template_items.[N].condition.period
    integer    **参数解释**：
    指标周期，单位是秒。如想了解各个云服务的指标原始周期可以参考[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。
    
    **约束限制**：
    不涉及。
    **取值范围**：
    
    枚举值。
    - 0代表立即触发，仅限事件场景使用。
    - 1代表指标的原始周期，比如RDS监控指标原始周期是60s，表示该RDS指标按60s周期为一个数据点参与告警计算。
    - 300代表指标按5分钟聚合周期为一个数据点参与告警计算。
    - 1200代表指标按20分钟聚合周期为一个数据点参与告警计算。
    - 3600代表指标按1小时聚合周期为一个数据点参与告警计算。
    - 14400代表指标按4小时聚合周期为一个数据点参与告警计算。
    - 86400代表指标按1天聚合周期为一个数据点参与告警计算。
    
    **默认取值**：
     不涉及。
  alarm_templates.[N].template_items.[N].condition.unit
    string    **参数解释**：
    数据的单位。
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[0,32]个字符。
    **默认取值**：
    不涉及。
  alarm_templates.[N].template_items.[N].condition.value
    number    **参数解释**：
    告警阈值。具体阈值取值请参见附录中各服务监控指标中取值范围，如[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)中ECS的CPU使用率cpu_util取值范围可配置80。
    **约束限制**：
    单一阈值时value和alarm_level配对使用，当hierarchical_value和value同时使用时以hierarchical_value为准。
    **取值范围**：
    最小值为-1.7976931348623157e+108，最大值为1.7976931348623157e+108。          
    **默认取值**：
    不涉及。
  alarm_templates.[N].template_items.[N].condition.suppress_duration
    integer    **参数解释**：
    告警抑制时间，单位为秒，对应页面上创建告警规则时告警策略最后一个字段，该字段主要为解决告警频繁的问题。
    **约束限制**：
    不涉及。
    **取值范围**：
    枚举值，只能为0、300、600、900、1800、3600、10800、21600、43200、86400。
    - 0：对于指标类告警，0代表告警一次。对于事件类告警，在立即触发场景中，0代表不抑制；在累计触发场景，0代表只告警一次。
    - 300代表满足告警触发条件后每5分钟告警一次。
    - 600代表满足告警触发条件后每10分钟告警一次。
    - 900代表满足告警触发条件后每15分钟告警一次。
    - 1800代表满足告警触发条件后每30分钟告警一次。
    - 3600代表满足告警触发条件后每60分钟告警一次。
    - 10800代表满足告警触发条件后每3小时告警一次。
    - 21600代表满足告警触发条件后每6小时告警一次。
    - 43200代表满足告警触发条件后每12小时告警一次。
    - 86400代表满足告警触发条件后每一天告警一次。
    **默认取值**：
    不涉及。
  alarm_templates.[N].template_items.[N].alarm_level
    integer    **参数解释**：
    告警级别。    
    **约束限制**：
    不涉及。
    **取值范围**：
    只能为1、2、3、4。
    - 1为紧急
    - 2为重要
    - 3为次要
    - 4为提示          
    **默认取值**：
    不涉及。
  alarm_templates.[N].template_id
    string    **参数解释**
    自定义告警模板的ID，如：at1603330892378wkDm77y6B
    **约束限制**：
    不涉及
    **取值范围**：
    以at开头，后跟字母、数字，长度最长为64
    **默认取值**：
    不涉及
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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alarm_templates": [
    {
      "dimension_name": "instance_id",
      "namespace": "SYS.ECS",
      "template_description": "创建自定义告警模板",
      "template_id": "at1604474818207Jo7o7R4Nj",
      "template_items": [
        {
          "alarm_level": 2,
          "condition": {
            "comparison_operator": "\u003e=",
            "count": 3,
            "filter": "average",
            "period": 1,
            "suppress_duration": 300,
            "unit": "%",
            "value": 90
          },
          "metric_name": "cpu_util"
        },
        {
          "alarm_level": 2,
          "condition": {
            "comparison_operator": "\u003e=",
            "count": 3,
            "filter": "average",
            "period": 1,
            "suppress_duration": 600,
            "unit": "%",
            "value": 90
          },
          "metric_name": "mem_util"
        }
      ],
      "template_name": "alarmTemplate-Test01"
    }
  ],
  "meta_data": {
    "count": 1,
    "marker": "",
    "total": 1
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
