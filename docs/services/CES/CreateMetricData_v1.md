# CreateMetricData

添加一条或多条指标监控数据。约束与限制：
1. 单次POST请求消息体大小不能超过512KB，否则请求会被服务端拒绝。
2. POST请求发送周期应小于最小聚合周期，否则会出现聚合数据点不连续。例如：聚合周期为5分钟，发送周期为7分钟，则5分钟情况的聚合数据会出现每10分钟才出现一个点。
3. POST请求体中数据收集时间（collect_time）的值必须从当前时间的前三天到当前时间后的十分钟之内某一时间，如果不在这个范围内，则不允许插入指标数据。
4. 如果指标上报时间（即调用指标上报接口的时间）与数据收集时间（collect_time）之间的延迟超过10分钟，CES在聚合数据时会丢弃此指标数据。您只能查看近2天的原始指标数据，聚合数据中不会显示这些延迟上报的指标。例如，14:20:00调用CES接口上报数据，请求体中的collect_time字段为14:05:00，表示延迟上报了15分钟。


- 云服务：CES（CES）
- 接口版本：v1
- 请求方式：`POST /V1.0/{{project_id}}/metric-data`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --[N].collect_time
    optional    integer    body    **参数解释**：
    数据收集时间 。UNIX时间戳，单位毫秒。
    **约束限制**：
    不涉及。
    **取值范围**：
    因为客户端到服务器端有延时，因此插入数据的时间戳应该在[当前时间-3天+10秒，当前时间+10分钟-10秒]区间内，保证到达服务器时不会因为传输时延造成数据不能插入数据库。
    **默认取值**：
    不涉及。
  --[N].metric.dimensions.[N].name
    optional    string    body    **参数解释**
    资源维度，如：弹性云服务器，则维度为instance_id；目前最大支持4个维度，各服务资源的维度名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **约束限制**
    不涉及
    **取值范围**
    由字母开头，后面可以包含字母、数字、_或-，长度为[1,32]个字符
    **默认取值**
    不涉及
  --[N].metric.dimensions.[N].value
    optional    string    body    **参数解释**
    资源维度值，为资源的实例ID，如：4270ff17-aba3-4138-89fa-820594c39755。
    **约束限制**
    不涉及
    **取值范围**
    长度为[1,256]个字符
    **默认取值**
    不涉及
  --[N].metric.metric_name
    optional    string    body    **参数解释**：
    指标ID，例如弹性云服务器的监控指标CPU使用率，对应的metric_name为cpu_util。各服务资源的指标名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **约束限制**：
    不涉及。
    **取值范围**：
    必须以字母开头，只能包含0-9/a-z/A-Z/_/-；如：弹性云服务器中的监控指标cpu_util，表示弹性服务器的CPU使用率；文档数据库中的指标mongo001_command_ps，表示command执行频率。字符串长度为[1,96]。
    **默认取值**：
    不涉及。
  --[N].metric.namespace
    optional    string    body    **参数解释**
    服务命名空间，样例：弹性云服务器的命名空间为SYS.ECS。
    各服务命名空间请参阅[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。
    **约束限制**
    不涉及
    **取值范围**
    格式为service.item，service和item以点号拼接组成。
    service和item必须以字母（大写或小写）开头，后面可以跟零个或多个字母（大写或小写）、数字、下划线（_），长度为[3,32]个字符
    **默认取值**
    不涉及
  --[N].ttl
    optional    integer    body    **参数解释**：
    数据的有效期，超出该有效期则自动删除该数据，单位秒。
    **约束限制**：
    不涉及。
    **取值范围**：
    大小为[1,604800]的整数。
    **默认取值**：
    不涉及。
  --[N].type
    optional    string    body    **参数解释**：
    数据类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    枚举值，只能是"int"或"float"。
    - int：整数
    - float：浮点数
    **默认取值**：
    不涉及。
  --[N].unit
    optional    string    body    **参数解释**：
    数据的单位。
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[0,32]个字符。
    **默认取值**：
    不涉及。
  --[N].value
    optional    number    body    **参数解释**：
    待添加的监控指标数据的值。
    **约束限制**：
    不涉及。
    **取值范围**：
    数值类型支持“整数”或“浮点数”。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud CES CreateMetricData/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES CreateMetricData/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "collect_time": 1,
    "metric": {
      "dimensions": [
        {
          "name": "value",
          "value": "value"
        }
      ],
      "metric_name": "value",
      "namespace": "value"
    },
    "ttl": 1,
    "type": "value",
    "unit": "value",
    "value": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CES CreateMetricData/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
