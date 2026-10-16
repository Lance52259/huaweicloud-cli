# ListEventDetail

根据事件监控名称，查询该事件发生的详细信息。

- 云服务：CES（CES）
- 接口版本：v1
- 请求方式：`GET /V1.0/{{project_id}}/event/{{event_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --event_name
    required    string    path    **参数解释**：
    事件名称，值为系统产生的事件名称或用户自定义上报的事件名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[1,64]个字符。
    **默认取值**：
    不涉及。
  --event_type
    required    string    query    **参数解释**：
    事件类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    值为EVENT.SYS或EVENT.CUSTOM。
    - EVENT.SYS：系统事件。
    - EVENT.CUSTOM：自定义事件。
    **默认取值**：
    不涉及。
  --event_level
    optional    string    query    **参数解释**：
    事件的级别。
    **约束限制**：
    不涉及。
    **取值范围**：
    值为Critical、Major、Minor、Info。
    - Critical: 紧急
    - Major: 重要
    - Minor: 次要
    - Info: 提示
    **默认取值**：
    不涉及。
  --event_source
    optional    string    query    **参数解释**：
    事件来源，取值为各云服务的命名空间。云服务的命名空间请参考“[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)”。
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[0,32]个字符。
    正则匹配：以字母开头，中间有一个点，包含字母、数字、下划线的字符串。
    **默认取值**：
    不涉及。
  --event_state
    optional    string    query    **参数解释**：
    事件的状态。
    **约束限制**：
    不涉及。
    **取值范围**：
    值为normal、warning、incident。
    - normal: 正常
    - warning: 警告
    - incident: 故障
    **默认取值**：
    不涉及。
  --event_user
    optional    string    query    **参数解释**：
    上报事件监控数据时用户的名称，也可为projectID。
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[0,64]个字符。
    正则匹配：由零个或多个字母、数字、下划线、横线、斜杠、空格、@ 符号或点号组成的字符串。
    **默认取值**：
    不涉及。
  --from
    optional    integer    query    **参数解释**：
    查询数据起始时间，UNIX时间戳，单位毫秒。例如：1605952700911。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    单次查询的条数限制，用于限制结果数据条数。
    **约束限制**：
    不涉及。
    **取值范围**：
    大小为[1,100]的整数
    **默认取值**：
    100
  --start
    optional    integer    query    **参数解释**：
    分页起始值。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    0
  --sub_event_type
    optional    string    query    **参数解释**：
    事件子类。
    **约束限制**：
    不涉及。
    **取值范围**：
    枚举类型
    - SUB_EVENT.OPS: 运维事件
    - SUB_EVENT.PLAN: 计划事件
    - SUB_EVENT.CUSTOM: 自定义事件
    **默认取值**：
    不涉及。
  --to
    optional    integer    query    **参数解释**：
    查询数据截止时间，UNIX时间戳，单位毫秒。
    **约束限制**：
    其中from必须小于to。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud CES ListEventDetail/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES ListEventDetail/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "event_name": "value",
    "project_id": "value"
  },
  "query": {
    "event_level": "value",
    "event_source": "value",
    "event_state": "value",
    "event_type": "value",
    "event_user": "value",
    "from": 1,
    "limit": 1,
    "start": 1,
    "sub_event_type": "value",
    "to": 1
  }
}
```

```bash
hcloud CES ListEventDetail/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  event_name
    string    **参数解释**：
    事件名称，值为系统产生的事件名称，或用户自定义上报的事件名称。
    **取值范围**：
    不涉及。
  event_type
    string    **参数解释**：
    事件类型。
    **取值范围**：
    值为EVENT.SYS或EVENT.CUSTOM。
    - EVENT.SYS: 系统事件。
    - EVENT.CUSTOM: 自定义事件。
  sub_event_type
    string    **参数解释**：
    事件子类。
    **取值范围**：
    枚举类型。
    当事件类型为系统事件时，参数值为SUB_EVENT.OPS或SUB_EVENT.PLAN。
    当事件类型为自定义事件时，参数值为SUB_EVENT.CUSTOM。
    - SUB_EVENT.OPS：运维事件。
    - SUB_EVENT.PLAN：计划事件。
    - SUB_EVENT.CUSTOM：自定义事件。
  event_users.[N]
    array<string>    **参数解释**：
    上报事件时用户的名称，也可能为projectID。
    **取值范围**：
    不涉及。
  event_sources.[N]
    array<string>    **参数解释**：
    事件来源。
    如果是系统事件则值为各服务的命名空间，可查看支持监控的服务列表。如果是自定义事件，则为用户自定义上报定义。
    **取值范围**：
    不涉及。
  event_info.[N]
    array<string>    一条事件监控详细信息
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
  "event_info": [
    {
      "detail": {
        "content": "{\"resourceSpecCode\":\"kc1.4xlarge.2.linux\",\"enterpriseProjectId\":\"6efb843e-391a-46a8-afc8-7fe51c9dd575\"}",
        "dimensions": [
          {
            "name": "cluster_id",
            "value": "xxxxxxxx002"
          }
        ],
        "event_level": "Minor",
        "event_state": "normal",
        "event_type": "EVENT.SYS",
        "event_user": "",
        "group_id": "",
        "resource_id": "ef8dad27-0488-4de7-bb43-1a0df9806d90",
        "resource_name": "CES-POROS-0001",
        "sub_event_type": "SUB_EVENT.OPS"
      },
      "event_id": "ev1606302402256R6doP5YeZ",
      "event_name": "rebootServer",
      "event_source": "SYS.ECS",
      "time": 1606302400000
    },
    {
      "detail": {
        "content": "{\"resourceSpecCode\":\"kc1.4xlarge.2.linux\",\"enterpriseProjectId\":\"6efb843e-391a-46a8-afc8-7fe51c9dd575\"}",
        "dimensions": [
          {
            "name": "cluster_id",
            "value": "xxxxxxxx002"
          }
        ],
        "event_level": "Minor",
        "event_state": "normal",
        "event_type": "EVENT.SYS",
        "event_user": "",
        "group_id": "",
        "resource_id": "ef8dad27-0488-4de7-bb43-1a0df9806d90",
        "resource_name": "CES-POROS-0001",
        "sub_event_type": "SUB_EVENT.PLAN"
      },
      "event_id": "ev1606296088071wGoAOxVYa",
      "event_name": "rebootServer",
      "event_source": "SYS.ECS",
      "time": 1606296086000
    },
    {
      "detail": {
        "content": "{\"resourceSpecCode\":\"c6.4xlarge.2.linux\",\"enterpriseProjectId\":\"129559eb-f795-4b5f-9e46-cbd43a462362\"}",
        "dimensions": [
          {
            "name": "cluster_id",
            "value": "xxxxxxxx002"
          }
        ],
        "event_level": "Minor",
        "event_state": "normal",
        "event_type": "EVENT.SYS",
        "event_user": "",
        "group_id": "",
        "resource_id": "0bfa63ee-31f5-40a9-b992-50992c80c58a",
        "resource_name": "ndrv2-pod-ops-0001",
        "sub_event_type": "SUB_EVENT.OPS"
      },
      "event_id": "ev1604654426090g7g37E6Yb",
      "event_name": "rebootServer",
      "event_source": "SYS.ECS",
      "time": 1604654425000
    }
  ],
  "event_name": "rebootServer",
  "event_sources": [
    "SYS.ECS"
  ],
  "event_type": "EVENT.SYS",
  "event_users": [
    ""
  ],
  "meta_data": {
    "total": 5
  },
  "sub_event_type": "SUB_EVENT.CUSTOM"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
