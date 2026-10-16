# ListEvents

查询事件监控列表，包括系统事件和自定义事件。

- 云服务：CES（CES）
- 接口版本：v1
- 请求方式：`GET /V1.0/{{project_id}}/events`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --event_name
    optional    string    query    **参数解释**
    事件名称，值为系统产生的事件名称，或用户自定义上报的事件名称
    **约束限制**
    不涉及
    **取值范围**
    必须以字母（大写或小写）开头，后面可以跟零个或多个字母（大写或小写）、数字、下划线（_），长度为[1,64]个字符
    **默认取值**
    不涉及
  --event_type
    optional    string    query    **参数解释**
    事件类型
    **约束限制**
    不涉及
    **取值范围**
    枚举值：
    - EVENT.SYS 系统事件
    - EVENT.CUSTOM 自定义事件
    **默认取值**
    不涉及
  --from
    optional    integer    query    **参数解释**
    查询数据起始时间，UNIX时间戳，单位毫秒
    **约束限制**
    不涉及
    **取值范围**
    毫秒级时间戳，范围为[1111111111111,9999999999999]
    **默认取值**
    不涉及
  --limit
    optional    integer    query    **参数解释**
    单次查询的条数限制
    **约束限制**
    不涉及
    **取值范围**
    条数限制为[1,100]
    **默认取值**
    100
  --start
    optional    string    query    **参数解释**
    分页起始值
    **约束限制**
    不涉及
    **取值范围**
    非负整数
    **默认取值**
    0
  --sub_event_type
    optional    string    query    **参数解释**
    事件子类型
    **约束限制**
    不涉及
    **取值范围**
    枚举值：
    - SUB_EVENT.OPS 运维事件
    - SUB_EVENT.PLAN 计划事件
    - SUB_EVENT.CUSTOM 自定义事件
    **默认取值**
    不涉及
  --to
    optional    integer    query    **参数解释**
    查询数据截止时间，UNIX时间戳，单位毫秒
    **约束限制**
    from必须小于to
    **取值范围**
    毫秒级时间戳，范围为[1111111111111,9999999999999]
    **默认取值**
    不涉及
```

## 请求示例

1. 执行 `hcloud CES ListEvents/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES ListEvents/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "event_name": "value",
    "event_type": "value",
    "from": 1,
    "limit": 1,
    "start": "value",
    "sub_event_type": "value",
    "to": 1
  }
}
```

```bash
hcloud CES ListEvents/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  events.[N].event_name
    string    **参数解释**
    事件名称
    **取值范围**
    不涉及
  events.[N].event_type
    string    **参数解释**
    事件类型
    **取值范围**
    枚举值：
    - EVENT.SYS 系统事件
    - EVENT.CUSTOM 自定义事件
  events.[N].sub_event_type
    string    **参数解释**
    事件子类型
    **取值范围**
    枚举值：
    - SUB_EVENT.OPS 运维事件
    - SUB_EVENT.PLAN 计划事件
    - SUB_EVENT.CUSTOM 自定义事件
  events.[N].event_count
    integer    **参数解释**
    选择查询的时间范围内，此事件发生的数量
    **取值范围**
    不涉及
  events.[N].latest_occur_time
    integer    **参数解释**
    此事件最近一次发生的时间
    **取值范围**
    不涉及
  events.[N].latest_event_source
    string    **参数解释**
    事件来源，如果是系统事件则值为各服务的命名空间。
    各服务命名空间请参阅[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。如果是自定义事件，则为用户自定义上报定义。
    **取值范围**
    不涉及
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
  "events": [
    {
      "event_count": 5,
      "event_name": "rebootServer",
      "event_type": "EVENT.SYS",
      "latest_event_source": "SYS.ECS",
      "latest_occur_time": 1606302400000,
      "sub_event_type": "SUB_EVENT.OPS"
    },
    {
      "event_count": 6,
      "event_name": "deleteVolume",
      "event_type": "EVENT.SYS",
      "latest_event_source": "SYS.EVS",
      "latest_occur_time": 1606300359126,
      "sub_event_type": "SUB_EVENT.PLAN"
    },
    {
      "event_count": 4,
      "event_name": "event_001",
      "event_type": "EVENT.CUSTOM",
      "latest_event_source": "TEST.System",
      "latest_occur_time": 1606499035522,
      "sub_event_type": "SUB_EVENT.CUSTOM"
    }
  ],
  "meta_data": {
    "total": 10
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
