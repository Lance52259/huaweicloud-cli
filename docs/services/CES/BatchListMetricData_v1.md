# BatchListMetricData

批量查询指定时间范围内指定指标的指定粒度的监控数据，目前最多支持500指标的批量查询。 对于不同的period取值和查询的指标数量，默认的最大查询区间(to-from)不同。 规则为"指标数量*(to-from)/监控周期<=3000"，若超出阈值，会自动调整from以满足规则。

- 云服务：CES（CES）
- 接口版本：v1
- 请求方式：`POST /V1.0/{{project_id}}/batch-query-metric-data`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --filter
    required    string    body    **参数解释**：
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
  --from
    required    integer    body    **参数解释**
    查询数据起始时间，UNIX时间戳，单位毫秒
    **约束限制**
    当period为1时，若(to- from) >4*3600*1000，则from调整为 to - 4*3600*1000
    当period为300时，若(to - from) >24*3600*1000，则from调整为 to - 24*3600*1000
    当period为1200时，若(to - from) >3*24*3600*1000，则from调整为 to - 3*24*3600*1000
    当period为3600时，若(to -from) > 10*24*3600*1000，则from调整为 to -10*24*3600*1000
    当period为14400时，若(to - from) >30*24*3600*1000，则from调整为 to - 30*24*3600*1000
    当period为86400时，若(to -from) > 180*24*3600*1000，则from调整为 to - 180*24*3600*1000
    **取值范围**
    毫秒级时间戳范围为[1111111111111,9999999999999]
    **默认取值**
    不涉及
  --metrics.[N].dimensions.[N].name
    required    string    body    **参数解释**
    资源维度，如：弹性云服务器，则维度为instance_id；目前最大支持4个维度，各服务资源的维度名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **约束限制**
    不涉及
    **取值范围**
    由字母开头，后面可以包含字母、数字、_或-，长度为[1,32]个字符
    **默认取值**
    不涉及
  --metrics.[N].dimensions.[N].value
    required    string    body    **参数解释**
    资源维度值，为资源的实例ID，如：4270ff17-aba3-4138-89fa-820594c39755。
    **约束限制**
    不涉及
    **取值范围**
    长度为[1,256]个字符
    **默认取值**
    不涉及
  --metrics.[N].metric_name
    required    string    body    **参数解释**：
    指标ID，例如弹性云服务器的监控指标CPU使用率，对应的metric_name为cpu_util。各服务资源的指标名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **约束限制**：
    不涉及。
    **取值范围**：
    必须以字母开头，只能包含0-9/a-z/A-Z/_/-；如：弹性云服务器中的监控指标cpu_util，表示弹性服务器的CPU使用率；文档数据库中的指标mongo001_command_ps，表示command执行频率。字符串长度为[1,96]。
    **默认取值**：
    不涉及。
  --metrics.[N].namespace
    required    string    body    **参数解释**
    服务命名空间，样例：弹性云服务器的命名空间为SYS.ECS。
    各服务命名空间请参阅[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。
    **约束限制**
    不涉及
    **取值范围**
    格式为service.item，service和item以点号拼接组成。
    service和item必须以字母（大写或小写）开头，后面可以跟零个或多个字母（大写或小写）、数字、下划线（_），长度为[3,32]个字符
    **默认取值**
    不涉及
  --period
    required    string    body    **参数解释**
    监控数据的聚合粒度，聚合解释可查看：“[[聚合含义](https://support.huaweicloud.com/ces_faq/ces_faq_0009.html)](tag:hc)[[聚合含义](https://support.huaweicloud.com/intl/zh-cn/ces_faq/ces_faq_0009.html)](tag:hk)[[聚合含义](https://support.huaweicloud.com/eu/ces_faq/ces_faq_0009.html)](tag:hws_eu)[[聚合含义](https://docs.otc.t-systems.com/usermanual/ces/ces_faq_0009.html)](tag:dt,dt_test)[《云监控服务用户指南》中“什么是聚合？”章节](tag:ax,cmcc,ctc,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)”。
    **约束限制**
    不涉及
    **取值范围**
    枚举值：
    - 1 监控资源的实时数据
    - 60 聚合1分钟粒度数据，表示1分钟一个数据点
    - 300 聚合5分钟粒度数据，表示5分钟一个数据点
    - 1200 聚合20分钟粒度数据，表示20分钟一个数据点
    - 3600 聚合1小时粒度数据，表示1小时一个数据点
    - 14400 聚合4小时粒度数据，表示4小时一个数据点
    - 86400 聚合1天粒度数据，表示1天一个数据点
    **默认取值**
    不涉及
  --to
    required    integer    body    **参数解释**
    查询数据截止时间，UNIX时间戳，单位毫秒
    **约束限制**
    from 必须小于to
    **取值范围**
    毫秒级时间戳范围为[1111111111111,9999999999999]
    **默认取值**
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CES BatchListMetricData/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES BatchListMetricData/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "filter": "average",
    "from": 1234567898765,
    "metrics": [
      {
        "dimensions": [
          {
            "name": "string",
            "value": "string"
          }
        ],
        "metric_name": "cpu_util",
        "namespace": "SYS.ECS"
      }
    ],
    "period": "1",
    "to": 1234567898765
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CES BatchListMetricData/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  metrics.[N].unit
    string    **参数解释**
    指标单位
    **取值范围**
    不涉及
  metrics.[N].datapoints.[N].max
    number    **参数解释**
    聚合周期内指标数据的最大值
    **取值范围**
    不涉及
  metrics.[N].datapoints.[N].min
    number    **参数解释**
    聚合周期内指标数据的最小值
    **取值范围**
    不涉及
  metrics.[N].datapoints.[N].average
    number    **参数解释**
    聚合周期内指标数据的平均值
    **取值范围**
    不涉及
  metrics.[N].datapoints.[N].sum
    number    **参数解释**
    聚合周期内指标数据的求和值
    **取值范围**
    不涉及
  metrics.[N].datapoints.[N].variance
    number    **参数解释**
    聚合周期内指标数据的方差
    **取值范围**
    不涉及
  metrics.[N].datapoints.[N].timestamp
    integer    **参数解释**
    指标采集时间，UNIX时间戳，单位毫秒
    **取值范围**
    不涉及
  metrics.[N].namespace
    string    **参数解释**
    服务命名空间
    **取值范围**
    不涉及
  metrics.[N].metric_name
    string    **参数解释**
    指标名称，例如弹性云服务器监控指标中的cpu_util。
    **取值范围**
    不涉及
  metrics.[N].dimensions.[N].name
    string    **参数解释**
    资源维度，如：弹性云服务器，则维度为instance_id；目前最大支持4个维度，各服务资源的维度名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **取值范围**
    由字母开头，后面可以包含字母、数字、_或-，长度为[1,32]个字符
  metrics.[N].dimensions.[N].value
    string    **参数解释**
    资源维度值，为资源的实例ID，如：4270ff17-aba3-4138-89fa-820594c39755。
    **取值范围**
    长度为[1,256]个字符
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "metrics": [
    {
      "datapoints": [
        {
          "average": 0,
          "timestamp": 1484401920000
        },
        {
          "average": 1,
          "timestamp": 1484407920000
        }
      ],
      "dimensions": [
        {
          "name": "instance_id",
          "value": "33328f02-3814-422e-b688-bfdba93d4050"
        }
      ],
      "metric_name": "cpu_util",
      "namespace": "MINE.APP",
      "unit": "request/s"
    },
    {
      "datapoints": [
        {
          "average": 2.3,
          "timestamp": 1484401920000
        },
        {
          "average": 1.2,
          "timestamp": 1484407920000
        }
      ],
      "dimensions": [
        {
          "name": "instance_id",
          "value": "33328f02-3814-422e-b688-bfdba93d4051"
        }
      ],
      "metric_name": "cpu_util",
      "namespace": "MINE.APP",
      "unit": "request/s"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
