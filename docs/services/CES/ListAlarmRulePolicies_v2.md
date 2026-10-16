# ListAlarmRulePolicies

根据告警规则ID查询策略列表

- 云服务：CES（CES）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/alarms/{{alarm_id}}/policies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --alarm_id
    required    string    path    **参数解释**：
    告警规则ID。    
    **约束限制**：
    不涉及。
    **取值范围**：
    以al开头，后跟22个数字或字母。字符长度为24
    **默认取值**：
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    分页大小。
    **约束限制**：
    不涉及。
    **取值范围**：
    1-100
    **默认取值**：
    10
  --offset
    optional    integer    query    **参数解释**：
    分页偏移量。
    **约束限制**：
    不涉及。
    **取值范围**：
    0-10000
    **默认取值**：
    0
```

## 请求示例

```bash
hcloud CES ListAlarmRulePolicies/v2 --cli-profile=profileName --project_id=value --alarm_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policies.[N].metric_name
    string    **参数解释**：
    资源的监控指标名称，各服务资源的指标名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **取值范围**：
    必须以字母开头，只能包含0-9/a-z/A-Z/_/-。字符长度最短为1，最大为96。如：弹性云服务器中的监控指标cpu_util，表示弹性服务器的CPU使用率；文档数据库中的指标mongo001_command_ps，表示command执行频率。
  policies.[N].extra_info.origin_metric_name
    string    **参数解释**：
    原始指标名称。
    **取值范围**：
    长度为[0,4096]个字符。
  policies.[N].extra_info.metric_prefix
    string    **参数解释**：
    指标名称前缀。
    **取值范围**：
    长度为[0,4096]个字符。
  policies.[N].extra_info.custom_proc_name
    string    **参数解释**：
    用户进程名称。
    **取值范围**：
    长度为[0,250]个字符。
  policies.[N].extra_info.metric_type
    string    **参数解释**：
    指标类型。
    **取值范围**：
    长度为[0,32]个字符。
  policies.[N].period
    integer    **参数解释**：
    告警条件判断周期,单位为秒。
    **取值范围**：
    枚举值。
    - 0是默认值，事件类告警该字段用0即可。
    - 1代表指标的原始周期，比如RDS监控指标原始周期是60s，表示该RDS指标按60s周期为一个数据点参与告警计算。
    - 300代表指标按5分钟聚合周期为一个数据点参与告警计算。
    - 1200代表指标按20分钟聚合周期为一个数据点参与告警计算。
    - 3600代表指标按1小时聚合周期为一个数据点参与告警计算。
    - 14400代表指标按4小时聚合周期为一个数据点参与告警计算。
    - 86400代表指标按1天聚合周期为一个数据点参与告警计算。
  policies.[N].filter
    string    **参数解释**：
    聚合方式。        
    **取值范围**：
    - average：平均值
    - variance：方差
    - min：最小值
    - max：最大值
    - sum：求和
  policies.[N].comparison_operator
    string    **参数解释**：
    阈值符号。    
    **取值范围**：
    支持的值为(>|<|>=|<=|=|!=|cycle_decrease|cycle_increase|cycle_wave);cycle_decrease为环比下降,cycle_increase为环比上升,cycle_wave为环比波动。
  policies.[N].value
    number    **参数解释**：
    告警阈值。具体阈值取值请参见[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。 
    **取值范围**：
    最小值为-1.7976931348623157e+108，最大值为1.7976931348623157e+108。
  policies.[N].hierarchical_value.critical
    number    **参数解释**：
    紧急级别的阈值。
    **取值范围**：
    [-1.7976931348623157e+108, 1.7976931348623157e+108]
  policies.[N].hierarchical_value.major
    number    **参数解释**：
    重要级别的阈值。
    **取值范围**：
    [-1.7976931348623157e+108, 1.7976931348623157e+108]
  policies.[N].hierarchical_value.minor
    number    **参数解释**：
    次要级别的阈值。
    **取值范围**：
    [-1.7976931348623157e+108, 1.7976931348623157e+108]
  policies.[N].hierarchical_value.info
    number    **参数解释**：
    提示级别的阈值。
    **取值范围**：
    [-1.7976931348623157e+108, 1.7976931348623157e+108]
  policies.[N].unit
    string    **参数解释**：
    数据的单位。   
    **取值范围**：
    长度为[0,32]个字符。
  policies.[N].type
    string    **参数解释**：
    告警策略类型，已废弃，不推荐使用。
    **取值范围**：
    不涉及。
  policies.[N].count
    integer    **参数解释**：
    告警连续触发次数。    
    **取值范围**：
    事件告警时参数值为1~180（包括1和180）；指标告警和站点告警时，次数采用枚举值，枚举值分别为：1、2、3、4、5、10、15、30、60、90、120、180。
  policies.[N].suppress_duration
    integer    **参数解释**：
    告警抑制时间，单位为秒，该字段主要为解决告警频繁的问题。
    **取值范围**：
    枚举值，只能为0、300、600、900、1800、3600、10800、21600、43200、86400。
    - 0：对于指标类告警，0代表告警一次，对于事件类告警，在立即触发场景中，0代表不抑制；在累计触发场景，0代表只告警一次。
    - 300代表满足告警触发条件后每5分钟告警一次。
    - 600代表满足告警触发条件后每10分钟告警一次。
    - 900代表满足告警触发条件后每15分钟告警一次。
    - 1800代表满足告警触发条件后每30分钟告警一次。
    - 3600代表满足告警触发条件后每60分钟告警一次。
    - 10800代表满足告警触发条件后每3小时告警一次。
    - 21600代表满足告警触发条件后每6小时告警一次。
    - 43200代表满足告警触发条件后每12小时告警一次。
    - 86400代表满足告警触发条件后每一天告警一次。
  policies.[N].level
    integer    **参数解释**：
    告警级别。   
    **取值范围**：
    只能为1、2、3、4。
    - 1：紧急
    - 2：重要
    - 3：次要
    - 4：提示
  policies.[N].namespace
    string    **参数解释**：
    各服务命名空间，请参阅[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。
    **取值范围**：
    格式为service.item；service和item必须是字符串，必须以字母开头，只能包含0-9/a-z/A-Z/_。长度为[0,32]个字符。
  policies.[N].dimension_name
    string    **参数解释**：
    资源维度名称，各服务资源的维度名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **取值范围**：
    必须以字母开头，多维度用","分隔，只能包含0-9/a-z/A-Z/_/-，每个维度的最大长度为32。目前最大支持4个维度。举例：单维度场景：instance_id；多维度场景：instance_id,disk
  count
    integer    **参数解释**：
    指定告警规则对应的策略总数。
    **取值范围**：
    0-100
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 10,
  "policies": [
    {
      "comparison_operator": "\u003e",
      "count": 3,
      "dimension_name": "instance_id",
      "extra_info": {},
      "filter": "average",
      "hierarchical_value": {
        "critical": 1
      },
      "level": 2,
      "metric_name": "disk_device_read_bytes_rate",
      "namespace": "AGT.ECS",
      "period": 1,
      "suppress_duration": 10800,
      "type": "",
      "unit": "byte/s",
      "value": 75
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
