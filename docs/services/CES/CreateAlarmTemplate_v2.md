# CreateAlarmTemplate

创建自定义告警模板

- 云服务：CES（CES）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/alarm-templates`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --policies.[N].comparison_operator
    required    string    body    **参数解释**：
    阈值符号。
    **约束限制**：
    指标告警可以使用的阈值符号有>、>=、<、<=、=、!=、cycle_decrease、cycle_increase、cycle_wave； 事件告警可以使用的阈值符号为>、>=、<、<=、=、!=。
    **取值范围**：
    支持的值为(>|<|>=|<=|=|!=|cycle_decrease|cycle_increase|cycle_wave);cycle_decrease为环比下降,cycle_increase为环比上升,cycle_wave为环比波动。
    **默认取值**：
    不涉及。
  --policies.[N].count
    required    integer    body    **参数解释**：
    告警连续触发次数。    
    **约束限制**：
    不涉及。
    **取值范围**：
    事件告警时参数值为1~180（包括1和180）；指标告警和站点告警时，次数采用枚举值，枚举值分别为：1、2、3、4、5、10、15、30、60、90、120、180。         
    **默认取值**：
    不涉及。
  --policies.[N].filter
    required    string    body    **参数解释**：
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
  --policies.[N].metric_name
    required    string    body    **参数解释**：
    资源的监控指标名称，各服务资源的指标名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **约束限制**：
    不涉及。
    **取值范围**：
    必须以字母开头，只能包含0-9/a-z/A-Z/_/-。字符长度最短为1，最大为96。如：弹性云服务器中的监控指标cpu_util，表示弹性服务器的CPU使用率；文档数据库中的指标mongo001_command_ps，表示command执行频率。        
    **默认取值**：
    不涉及。
  --policies.[N].namespace
    required    string    body    **参数解释**：
    查询服务的命名空间，各服务命名空间请参阅[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。
    **约束限制**：
    不涉及。
    **取值范围**：
    格式为service.item；service和item必须是字符串，必须以字母开头，只能包含0-9/a-z/A-Z/_。字符串的长度必须在 3 到 32个字符之间。
    **默认取值**：
    不涉及。
  --policies.[N].period
    required    integer    body    **参数解释**：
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
  --template_name
    required    string    body    **参数解释**：
    告警模板的名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    以字母或汉字开头，可包含字母、数字、汉字、_、-，长度为[1,128]个字符。          
    **默认取值**：
    不涉及。
  --is_overwrite
    optional    boolean    body    **参数解释**：
    是否对模板名称已经存在的告警模板进行覆盖。
    **约束限制**：
    不涉及。
    **取值范围**：
    布尔值。
    - true:覆盖同名告警模板。
    - false：不覆盖，新建告警模板。          
    **默认取值**：
    false
  --policies.[N].alarm_level
    optional    integer    body    **参数解释**：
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
  --policies.[N].dimension_name
    optional    string    body    **参数解释**：
    资源维度。    
    **约束限制**：
    事件告警模板DimensionName为空
    **取值范围**：
    必须以字母开头，多维度用","分隔，只能包含0-9/a-z/A-Z/_/-，每个维度的最大长度为32。目前最大支持4个维度。字符串总最大长度为131。举例：单维度场景：instance_id；多维度场景：instance_id,disk       
    **默认取值**：
    不涉及。
  --policies.[N].extra_info.custom_proc_name
    optional    string    body    **参数解释**：
    用户进程名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[0,250]个字符。         
    **默认取值**：
    不涉及。
  --policies.[N].extra_info.metric_prefix
    optional    string    body    **参数解释**：
    指标名称前缀。
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[0,4096]个字符。         
    **默认取值**：
    不涉及。
  --policies.[N].extra_info.metric_type
    optional    string    body    **参数解释**：
    指标类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[0,32]个字符。         
    **默认取值**：
    不涉及。
  --policies.[N].extra_info.origin_metric_name
    optional    string    body    **参数解释**：
    原始指标名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[0,4096]个字符。         
    **默认取值**：
    不涉及。
  --policies.[N].hierarchical_value.critical
    optional    number    body    **参数解释**：
    紧急级别的阈值。
    **约束限制**：
    不涉及。
    **取值范围**：
    [-1.7976931348623157e+108, 1.7976931348623157e+108]          
    **默认取值**：
    不涉及。
  --policies.[N].hierarchical_value.info
    optional    number    body    **参数解释**：
    提示级别的阈值。
    **约束限制**：
    不涉及。
    **取值范围**：
    [-1.7976931348623157e+108, 1.7976931348623157e+108]          
    **默认取值**：
    不涉及。
  --policies.[N].hierarchical_value.major
    optional    number    body    **参数解释**：
    重要级别的阈值。
    **约束限制**：
    不涉及。
    **取值范围**：
    [-1.7976931348623157e+108, 1.7976931348623157e+108]          
    **默认取值**：
    不涉及。
  --policies.[N].hierarchical_value.minor
    optional    number    body    **参数解释**：
    次要级别的阈值。
    **约束限制**：
    不涉及。
    **取值范围**：
    [-1.7976931348623157e+108, 1.7976931348623157e+108]          
    **默认取值**：
    不涉及。
  --policies.[N].selected_unit
    optional    string    body    **参数解释**：
    用户在页面中选择的指标单位， 用于后续指标数据回显和计算。字符串最大长度为64。   
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[0,64]个字符。       
    **默认取值**：
    不涉及。
  --policies.[N].suppress_duration
    optional    integer    body    **参数解释**：
    告警抑制周期，单位为秒。
    **约束限制**：
    不涉及。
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
    **默认取值**：
    不涉及。
  --policies.[N].type
    optional    string    body    **参数解释**：
    告警策略类型，已废弃，不推荐使用。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --policies.[N].unit
    optional    string    body    **参数解释**：
    数据的单位字符串，长度不超过32。
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[0,32]个字符   
    **默认取值**：
    不涉及。
  --policies.[N].value
    optional    number    body    **参数解释**：
    告警阈值。
    **约束限制**：
    单一阈值时value和alarm_level配对使用，当hierarchical_value和value同时使用时以hierarchical_value为准。
    **取值范围**：
    不涉及。          
    **默认取值**：
    不涉及。
  --template_description
    optional    string    body    **参数解释**：
    告警模板的描述    
    **约束限制**：
    不涉及。
    **取值范围**：
    长度范围[0,256]。         
    **默认取值**：
    空字符串。
  --template_type
    optional    integer    body    **参数解释**：
    自定义告警模板类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    枚举值。
    - 0：指标。
    - 2： 事件。          
    **默认取值**：
    0
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CES CreateAlarmTemplate/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES CreateAlarmTemplate/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "is_overwrite": false,
    "policies": [
      {
        "alarm_level": 2,
        "comparison_operator": "\u003e=",
        "count": 5,
        "dimension_name": "instance_id",
        "extra_info": {
          "custom_proc_name": "string",
          "metric_prefix": "string",
          "metric_type": "string",
          "origin_metric_name": "string"
        },
        "filter": "sum",
        "hierarchical_value": {
          "critical": 12,
          "info": 4,
          "major": 10,
          "minor": 8
        },
        "metric_name": "cpu_util",
        "namespace": "SYS.ECS",
        "period": 300,
        "selected_unit": "Byte/s",
        "suppress_duration": 300,
        "type": "string",
        "unit": "bit/s",
        "value": 2
      }
    ],
    "template_description": "hello world",
    "template_name": "my_template",
    "template_type": 0
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CES CreateAlarmTemplate/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  template_id
    string    **参数解释**：
    告警模板的ID。
    **取值范围**：
    以at开头，后跟字母、数字，长度为[2,64]个字符。
  overwrite_result.success_ids
    string    **参数解释**：已覆盖的模板ID值。
    **取值范围**：长度为[2,64]个字符。
  overwrite_result.failed_ids
    string    **参数解释**：未覆盖的模板ID值。
    **取值范围**：长度为[2,64]个字符。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "template_id": "at1628592157541dB1klWgY6"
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
