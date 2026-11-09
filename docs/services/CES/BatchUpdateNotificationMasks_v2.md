# BatchUpdateNotificationMasks

批量设置告警通知屏蔽规则

- 云服务：CES（CES）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/notification-masks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --mask_type
    required    string    body    **参数解释**：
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
    枚举值:
    - ALARM_RULE：通过告警规则屏蔽告警通知。
    - RESOURCE：通过资源屏蔽告警通知。
    - RESOURCE_POLICY_NOTIFICATION：通过告警策略屏蔽告警通知。
    - RESOURCE_POLICY_ALARM：（已废弃，不推荐使用）通过屏蔽告警计算来屏蔽告警通知。
    - EVENT.SYS: 通过事件来屏蔽告警
    **默认取值**：
    不涉及。
  --effective_timezone
    optional    string    body    **参数解释**：
    时区，形如："GMT-08:00"、"GMT+08:00"、"GMT+0:00"。   
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[1,16]个字符。          
    **默认取值**：
    不涉及。
  --end_date
    optional    string    body    **参数解释**：
    屏蔽截止日期。          
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度为10，格式为：yyyy-MM-dd          
    **默认取值**：
    不涉及。
  --end_time
    optional    string    body    **参数解释**：
    屏蔽截止时间。         
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度为8，格式为：HH:mm:ss        
    **默认取值**：
    不涉及。
  --mask_name
    optional    string    body    **参数解释**：
    屏蔽规则名称。   
    **约束限制**：
    不涉及。
    **取值范围**：
    只能为字母、数字、汉字、-、_，长度为[1,64]个字符。     
    **默认取值**：
    不涉及。
  --metric_names.[N]
    optional    array<string>    body    **参数解释**：
    资源的监控指标名称，各服务资源的指标名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **约束限制**：
    不涉及。
    **取值范围**：
    必须以字母开头，只能包含0-9/a-z/A-Z/_/-。字符长度最短为1，最大为96。如：弹性云服务器中的监控指标cpu_util，表示弹性服务器的CPU使用率；文档数据库中的指标mongo001_command_ps，表示command执行频率。        
    **默认取值**：
    不涉及。
  --product_metrics.[N].dimension_name
    optional    string    body    **参数解释**：
    按云产品维度屏蔽时的资源维度信息。   
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[0,128]个字符，有多个时用","连接。   
    **默认取值**：
    不涉及。
  --product_metrics.[N].metric_name
    optional    string    body    **参数解释**：
    资源的监控指标名称，各服务资源的指标名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **约束限制**：
    不涉及。
    **取值范围**：
    必须以字母开头，只能包含0-9/a-z/A-Z/_/-。字符长度最短为1，最大为96。如：弹性云服务器中的监控指标cpu_util，表示弹性服务器的CPU使用率；文档数据库中的指标mongo001_command_ps，表示command执行频率。        
    **默认取值**：
    不涉及。
  --product_name
    optional    string    body    **参数解释**：
    [天翼云、移动云不支持该字段。](tag:ctc,cmcc)资源层级为云产品时的云产品名称
    **约束限制**：
    不涉及
    **取值范围**：
    长度为[0,128]个字符。
    **默认取值**：
    不涉及。
  --resource_level
    optional    string    body    **参数解释**：
    [天翼云、移动云不支持该字段。](tag:ctc,cmcc)资源层级。
    **约束限制**：
    不涉及。
    **取值范围**：
    枚举值。
    - product：资源层级为云产品
    - dimension：资源层级为子维度
    **默认取值**：
    不涉及。
  --resources.[N].dimensions.[N].name
    optional    string    body    **参数解释**
    资源维度名称，如：弹性云服务器，则维度为instance_id；各服务资源的维度名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **约束限制**
    不涉及
    **取值范围**
    由字母开头，后面可以包含字母、数字、_或-，长度为[1,32]个字符
    **默认取值**
    不涉及
  --resources.[N].dimensions.[N].value
    optional    string    body    **参数解释**
    资源维度值，为资源的实例ID，如：4270ff17-aba3-4138-89fa-820594c39755。
    **约束限制**
    不涉及
    **取值范围**
    长度为[1,256]个字符
    **默认取值**
    不涉及
  --resources.[N].namespace
    optional    string    body    **参数解释**
    查询服务的命名空间，各服务命名空间请参阅[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)
    **约束限制**
    不涉及
    **取值范围**
    格式为service.item；service和item必须是字符串，必须以字母开头，只能包含0-9/a-z/A-Z/_。字符串的长度必须在 3 到 32个字符之间。
    **默认取值**
    不涉及
  --start_date
    optional    string    body    **参数解释**：
    屏蔽起始日期。          
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度为10，格式为：yyyy-MM-dd          
    **默认取值**：
    不涉及。
  --start_time
    optional    string    body    **参数解释**：
    屏蔽起始时间。         
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度为8，格式为：HH:mm:ss        
    **默认取值**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CES BatchUpdateNotificationMasks/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES BatchUpdateNotificationMasks/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "effective_timezone": "GMT-08:00",
    "end_date": "2026-06-01T00:00:00Z",
    "end_time": "HH:mm:ss",
    "mask_name": "mn_test",
    "mask_type": "START_END_TIME",
    "metric_names": [
      {}
    ],
    "product_metrics": [
      {
        "dimension_name": "string",
        "metric_name": "cpu_util"
      }
    ],
    "product_name": "string",
    "relation_ids": [
      {}
    ],
    "relation_type": "ALARM_RULE",
    "resource_level": "dimension",
    "resources": [
      {
        "dimensions": [
          {
            "name": "instance_id",
            "value": "4270ff17-aba3-4138-89fa-820594c39755"
          }
        ],
        "namespace": "SYS.ECS"
      }
    ],
    "start_date": "2026-06-01T00:00:00Z",
    "start_time": "HH:mm:ss"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CES BatchUpdateNotificationMasks/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  relation_ids.[N]
    array<string>    **参数解释**：
    关联ID      
    **取值范围**：
    取值为告警规则ID、告警策略ID。只能包含字母、数字、“-”，长度为[1,64]个字符。
  notification_mask_id
    string    **参数解释**：
    屏蔽规则ID
    **取值范围**：
    以nm开头，后跟[0,62]位字母或数字。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "notification_mask_id": "nm123232232341232132",
  "relation_ids": [
    "al16558829757444BVVxr999"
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
