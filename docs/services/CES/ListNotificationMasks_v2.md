# ListNotificationMasks

批量查询指定类型的通知屏蔽规则，目前最多支持100个通知屏蔽规则的批量查询。

- 云服务：CES（CES）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/notification-masks/batch-query`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    **参数解释**：
    分页大小
    **约束限制**：
    不涉及
    **取值范围**：
    整数，[1,100]
    **默认取值**：
    100
  --offset
    optional    integer    query    **参数解释**：
    分页偏移量
    **约束限制**：
    不涉及
    **取值范围**：
    整数，[0,10000]
    **默认取值**：
    0
  --sort_dir
    optional    string    query    **参数解释**：
    排序顺序，与sort_key同时使用。
    **约束限制**：
    不涉及。
    **取值范围**：
    - DESC：降序排序。
    - ASC：升序排序。
    **默认取值**：
    不涉及。
  --sort_key
    optional    string    query    **参数解释**：
    排序关键字，与sort_dir同时使用。
    **约束限制**：
    目前只支持create_time与update_time
    **取值范围**：
    - create_time：按创建时间排序
    - update_time：按修改时间排序
    **默认取值**：
    不涉及。
  --relation_ids.[N]
    required    array<string>    body    **参数解释**：
    关联ID，为告警规则ID或者告警策略ID
    **约束限制**：
    不涉及。
    **取值范围**：
    只能包含字母、数字、“-”，长度为[1,64]个字符。     
    **默认取值**：
    不涉及。
  --relation_type
    required    string    body    **参数解释**：
    屏蔽告警通知的实现方式。
    **约束限制**：
    不涉及。
    **取值范围**：
    枚举值，长度为[1,32]个字符，取值为:
    - ALARM_RULE：通过告警规则屏蔽告警通知。
    - RESOURCE：通过资源屏蔽告警通知。使用方式：《告警屏蔽》页面点击《创建告警屏蔽》按钮，选择资源屏蔽。
    - RESOURCE_POLICY_NOTIFICATION：通过告警策略屏蔽告警通知。使用方式：《告警屏蔽》页面点击《创建告警屏蔽》按钮，选择策略屏蔽。
    - EVENT.SYS：屏蔽事件类告警通知。使用方式：《告警屏蔽》页面点击《创建告警屏蔽》按钮，选择事件屏蔽。
    - RESOURCE_POLICY_ALARM：（已废弃，不推荐使用）通过屏蔽告警计算来屏蔽告警通知。
    - DEFAULT：（已废弃，不推荐使用）默认包含RESOURCE、RESOURCE_POLICY_NOTIFICATION、EVENT.SYS
    **默认取值**：
    不涉及。
  --dimensions.[N].name
    optional    string    body    **参数解释**
    资源维度名称，如：弹性云服务器，则维度为instance_id；各服务资源的维度名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **约束限制**
    不涉及
    **取值范围**
    由字母开头，后面可以包含字母、数字、_或-，长度为[1,32]个字符
    **默认取值**
    不涉及
  --dimensions.[N].value
    optional    string    body    **参数解释**
    资源维度值，为资源的实例ID，如：4270ff17-aba3-4138-89fa-820594c39755。
    **约束限制**
    不涉及
    **取值范围**
    长度为[1,256]个字符
    **默认取值**
    不涉及
  --mask_id
    optional    string    body    **参数解释**：
    屏蔽规则ID,可选。
    **约束限制**：
    不涉及。
    **取值范围**：
    以nm开头，后跟[0,62]个英文或数字。
    **默认取值**：
    不涉及。
  --mask_name
    optional    string    body    **参数解释**：
    屏蔽规则名称,可选。
    **约束限制**：
    不涉及。
    **取值范围**：
    只能为字母、数字、汉字、-、_，长度为[1,64]个字符。
    **默认取值**：
    不涉及。
  --mask_status
    optional    string    body    **参数解释**：
    屏蔽状态,可选。
    **约束限制**：
    不涉及。
    **取值范围**：
    - MASK_EFFECTIVE：已生效。
    - MASK_INEFFECTIVE：未生效。
    **默认取值**：
    不涉及。
  --metric_name
    optional    string    body    **参数解释**：
    资源的监控指标名称，各服务资源的指标名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **约束限制**：
    不涉及。
    **取值范围**：
    必须以字母开头，只能包含0-9/a-z/A-Z/_/-。字符长度最短为1，最大为96。如：弹性云服务器中的监控指标cpu_util，表示弹性服务器的CPU使用率；文档数据库中的指标mongo001_command_ps，表示command执行频率。        
    **默认取值**：
    不涉及。
  --namespace
    optional    string    body    **参数解释**：
    查询服务的命名空间，各服务命名空间请参阅[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。
    **约束限制**：
    不涉及。
    **取值范围**：
    格式为service.item；service和item必须是字符串，必须以字母开头，只能包含0-9/a-z/A-Z/_。字符串的长度必须在 3 到 32个字符之间。
    **默认取值**：
    不涉及。
  --resource_id
    optional    string    body    **参数解释**：
    资源维度值,提供一个维度的资源ID即可,可选
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[1,700]个字符。
    **默认取值**：
    不涉及。
  --resource_level
    optional    string    body    **参数解释**：
    资源层级。
    **约束限制**：
    不涉及。
    **取值范围**：
    - product: 云产品  
    - dimension: 子维度
    **默认取值**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CES ListNotificationMasks/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES ListNotificationMasks/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "dimensions": [
      {
        "name": "instance_id",
        "value": "4270ff17-aba3-4138-89fa-820594c39755"
      }
    ],
    "mask_id": "nm1689737291469aj38xNVLK",
    "mask_name": "mn_test",
    "mask_status": "MASK_EFFECTIVE",
    "metric_name": "cpu_util",
    "namespace": "SYS.ECS",
    "relation_ids": [
      {}
    ],
    "relation_type": "DEFAULT",
    "resource_id": "dse23xw43",
    "resource_level": "dimension"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CES ListNotificationMasks/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  notification_masks.[N].notification_mask_id
    string    **参数解释**：
    屏蔽规则ID
    **约束限制**：
    不涉及
    **取值范围**：
    以nm开头，后跟[0,62]位字母或数字。
    **默认取值**：
    不涉及
  notification_masks.[N].mask_name
    string    **参数解释**：
    屏蔽规则名称。   
    **约束限制**：
    不涉及。
    **取值范围**：
    只能为字母、数字、汉字、-、_，长度为[1,64]个字符。     
    **默认取值**：
    不涉及。
  notification_masks.[N].relation_type
    string    **参数解释**：
    屏蔽告警通知的实现方式。
    **约束限制**：
    不涉及。
    **取值范围**：
    枚举值:
    - ALARM_RULE：通过告警规则屏蔽告警通知。
    - RESOURCE：通过资源屏蔽告警通知。
    - RESOURCE_POLICY_NOTIFICATION：通过告警策略屏蔽告警通知。
    - RESOURCE_POLICY_ALARM：（已废弃，不推荐使用）通过屏蔽告警计算来屏蔽告警通知。
    - EVENT.SYS: 通过事件来屏蔽告警
    **默认取值**：
    不涉及。
  notification_masks.[N].relation_id
    string    **参数解释**：
    关联ID，为告警规则ID或者告警策略ID
    **约束限制**：
    不涉及。
    **取值范围**：
    只能包含字母、数字、“-”，长度为[1,64]个字符。     
    **默认取值**：
    不涉及。
  notification_masks.[N].resource_type
    string    **参数解释**：
    屏蔽资源类型。
    **约束限制**：
    不涉及。
    **取值范围**:
    - ALL_INSTANCE：全部资源
    - MULTI_INSTANCE：多实例资源
    **默认取值**：
    不涉及。
  notification_masks.[N].metric_names.[N]
    array<string>    **参数解释**：
    资源的监控指标名称，各服务资源的指标名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **取值范围**：
    必须以字母开头，只能包含0-9/a-z/A-Z/_/-。字符长度最短为1，最大为96。如：弹性云服务器中的监控指标cpu_util，表示弹性服务器的CPU使用率；文档数据库中的指标mongo001_command_ps，表示command执行频率。
  notification_masks.[N].product_metrics.[N].dimension_name
    string    **参数解释**：
    按云产品维度屏蔽时的资源维度信息。   
    **取值范围**：
    长度为[0,128]个字符，有多个时用","连接。
  notification_masks.[N].product_metrics.[N].metric_name
    string    **参数解释**：
    资源的监控指标名称，各服务资源的指标名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **约束限制**：
    不涉及。
    **取值范围**：
    必须以字母开头，只能包含0-9/a-z/A-Z/_/-。字符长度最短为1，最大为96。如：弹性云服务器中的监控指标cpu_util，表示弹性服务器的CPU使用率；文档数据库中的指标mongo001_command_ps，表示command执行频率。        
    **默认取值**：
    不涉及。
  notification_masks.[N].resource_level
    string    **参数解释**：
    资源层级。
    **取值范围**：
    枚举值。
    - product：资源层级为云产品
    - dimension：资源层级为子维度
  notification_masks.[N].product_name
    string    **参数解释**：
    资源为云产品时的云产品名称
    **取值范围**：
    长度为[0,128]个字符。
  notification_masks.[N].resources.[N].namespace
    string    **参数解释**：
    查询服务的命名空间，各服务命名空间请参阅[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。
    **约束限制**：
    不涉及。
    **取值范围**：
    格式为service.item；service和item必须是字符串，必须以字母开头，只能包含0-9/a-z/A-Z/_。字符串的长度必须在 3 到 32个字符之间。
    **默认取值**：
    不涉及。
  notification_masks.[N].resources.[N].dimension_names.[N]
    array<string>    **参数解释**：
    资源的维度信息，多个维度通过字母序排序后逗号拼接。
    **取值范围**：
    长度为[1,131]个字符。
  notification_masks.[N].mask_status
    string    **参数解释**：
    屏蔽状态。
    **约束限制**：
    不涉及。
    **取值范围**：
    - UN_MASKED：未屏蔽
    - MASK_EFFECTIVE：已生效
    - MASK_INEFFECTIVE：未生效
    **默认取值**：
    不涉及。
  notification_masks.[N].mask_type
    string    **参数解释**：
    屏蔽类型。         
    **约束限制**：
    不涉及。
    **取值范围**：
    只能为START_END_TIME、FOREVER_TIME、CYCLE_TIME
    - START_END_TIME：按起止时间屏蔽。
    - FOREVER_TIME：永久时间屏蔽。
    - CYCLE_TIME：按周期时间屏蔽。          
    **默认取值**：
    不涉及。
  notification_masks.[N].create_time
    integer    **参数解释**：
    告警屏蔽的创建时间，UNIX时间戳，单位毫秒。
    **约束限制**：
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**：
    不涉及。
  notification_masks.[N].update_time
    integer    **参数解释**：
    告警屏蔽的更新时间，UNIX时间戳，单位毫秒。
    **约束限制**：
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**：
    不涉及。
  notification_masks.[N].start_date
    string    **参数解释**：
    屏蔽起始日期。          
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度为10，格式为：yyyy-MM-dd          
    **默认取值**：
    不涉及。
  notification_masks.[N].start_time
    string    **参数解释**：
    屏蔽起始时间。         
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度为8，格式为：HH:mm:ss        
    **默认取值**：
    不涉及。
  notification_masks.[N].end_date
    string    **参数解释**：
    屏蔽截止日期。          
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度为10，格式为：yyyy-MM-dd          
    **默认取值**：
    不涉及。
  notification_masks.[N].end_time
    string    **参数解释**：
    屏蔽截止时间。         
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度为8，格式为：HH:mm:ss        
    **默认取值**：
    不涉及。
  notification_masks.[N].effective_timezone
    string    **参数解释**：
    时区，形如："GMT-08:00"、"GMT+08:00"、"GMT+0:00"。   
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[1,16]个字符。          
    **默认取值**：
    不涉及。
  notification_masks.[N].policies.[N].alarm_policy_id
    string    **参数解释**：
    告警策略ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[1,64]个字符，只能包含字母、数字、-
    **默认取值**：
    不涉及。
  notification_masks.[N].policies.[N].metric_name
    string    **参数解释**：
    资源的监控指标名称，各服务资源的指标名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **约束限制**：
    不涉及。
    **取值范围**：
    必须以字母开头，只能包含0-9/a-z/A-Z/_/-。字符长度最短为1，最大为96。如：弹性云服务器中的监控指标cpu_util，表示弹性服务器的CPU使用率；文档数据库中的指标mongo001_command_ps，表示command执行频率。        
    **默认取值**：
    不涉及。
  notification_masks.[N].policies.[N].extra_info.origin_metric_name
    string    **参数解释**：
    原始指标名称。
    **取值范围**：
    长度为[0,4096]个字符。
  notification_masks.[N].policies.[N].extra_info.metric_prefix
    string    **参数解释**：
    指标名称前缀。
    **取值范围**：
    长度为[0,4096]个字符。
  notification_masks.[N].policies.[N].extra_info.custom_proc_name
    string    **参数解释**：
    用户进程名称。
    **取值范围**：
    长度为[0,250]个字符。
  notification_masks.[N].policies.[N].extra_info.metric_type
    string    **参数解释**：
    指标类型。
    **取值范围**：
    长度为[0,32]个字符。
  notification_masks.[N].policies.[N].period
    integer    **参数解释**：
    告警条件判断周期,单位为秒。
    **约束限制**：
    不涉及。
    **取值范围**：
    枚举值。
    - 0是默认值，事件类告警该字段用0即可。
    - 1代表指标的原始周期，比如RDS监控指标原始周期是60s，表示该RDS指标按60s周期为一个数据点参与告警计算。
    - 300代表指标按5分钟聚合周期为一个数据点参与告警计算。
    - 1200代表指标按20分钟聚合周期为一个数据点参与告警计算。
    - 3600代表指标按1小时聚合周期为一个数据点参与告警计算。
    - 14400代表指标按4小时聚合周期为一个数据点参与告警计算。
    - 86400代表指标按1天聚合周期为一个数据点参与告警计算。
    **默认取值**：
    不涉及。
  notification_masks.[N].policies.[N].filter
    string    **参数解释**：
    聚合方式。        
    **约束限制**：
    period为1（原始值）时filter字段不生效，默认为average。period大于1时filter才起作用。
    **取值范围**：
    - average：平均值
    - variance：方差
    - min：最小值
    - max：最大值
    - sum：求和
    **默认取值**：
    不涉及。
  notification_masks.[N].policies.[N].comparison_operator
    string    **参数解释**：
    阈值符号。
    **约束限制**：
    指标告警可以使用的阈值符号有>、>=、<、<=、=、!=、cycle_decrease、cycle_increase、cycle_wave； 事件告警可以使用的阈值符号为>、>=、<、<=、=、!=。
    **取值范围**：
    支持的值为(>|<|>=|<=|=|!=|cycle_decrease|cycle_increase|cycle_wave);cycle_decrease为环比下降,cycle_increase为环比上升,cycle_wave为环比波动。
    **默认取值**：
    不涉及。
  notification_masks.[N].policies.[N].value
    number    **参数解释**：
    告警阈值。具体阈值取值请参见[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。   
    **约束限制**：
    单一阈值时value和alarm_level配对使用，当hierarchical_value和value同时使用时以hierarchical_value为准。
    **取值范围**：
    最小值为-1.7976931348623157e+108，最大值为1.7976931348623157e+108。          
    **默认取值**：
    不涉及。
  notification_masks.[N].policies.[N].hierarchical_value.critical
    number    **参数解释**：
    紧急级别的阈值。
    **取值范围**：
    [-1.7976931348623157e+108, 1.7976931348623157e+108]
  notification_masks.[N].policies.[N].hierarchical_value.major
    number    **参数解释**：
    重要级别的阈值。
    **取值范围**：
    [-1.7976931348623157e+108, 1.7976931348623157e+108]
  notification_masks.[N].policies.[N].hierarchical_value.minor
    number    **参数解释**：
    次要级别的阈值。
    **取值范围**：
    [-1.7976931348623157e+108, 1.7976931348623157e+108]
  notification_masks.[N].policies.[N].hierarchical_value.info
    number    **参数解释**：
    提示级别的阈值。
    **取值范围**：
    [-1.7976931348623157e+108, 1.7976931348623157e+108]
  notification_masks.[N].policies.[N].unit
    string    **参数解释**：
    数据的单位。   
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[0,32]个字符。        
    **默认取值**：
    不涉及。
  notification_masks.[N].policies.[N].count
    integer    **参数解释**：
    告警连续触发次数。    
    **约束限制**：
    不涉及。
    **取值范围**：
    事件告警时参数值为1~180（包括1和180）；指标告警和站点告警时，次数采用枚举值，枚举值分别为：1、2、3、4、5、10、15、30、60、90、120、180。         
    **默认取值**：
    不涉及。
  notification_masks.[N].policies.[N].type
    string    **参数解释**：
    告警策略类型，已废弃，不推荐使用。   
    **取值范围**：
    不涉及。
  notification_masks.[N].policies.[N].suppress_duration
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
  notification_masks.[N].policies.[N].alarm_level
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
  notification_masks.[N].policies.[N].namespace
    string    **参数解释**：
    查询服务的命名空间，各服务命名空间请参阅[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。
    **约束限制**：
    不涉及。
    **取值范围**：
    格式为service.item；service和item必须是字符串，必须以字母开头，只能包含0-9/a-z/A-Z/_。字符串的长度必须在 3 到 32个字符之间。
    **默认取值**：
    不涉及。
  notification_masks.[N].policies.[N].dimension_name
    string    **参数解释**：
    按云产品维度屏蔽时的资源维度信息，有多个时用","连接。
    **取值范围**：
    长度为[0,128]个字符。
  notification_masks.[N].policies.[N].selected_unit
    string    **参数解释**：
    用户在页面中选择的指标单位， 用于后续指标数据回显和计算。字符串最大长度为64。   
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[0,64]个字符。       
    **默认取值**：
    不涉及。
  count
    integer    **参数解释**：
    通知屏蔽列表总数
    **取值范围**：
    [0,99999]
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 100,
  "notification_masks": [
    "string"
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
