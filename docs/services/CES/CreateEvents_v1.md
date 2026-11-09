# CreateEvents

上报自定义事件。事件的time、project_id、event_source、event_name、event_type、sub_event_type、event_state、event_level、event_user、resource_id、resource_name字段相同时，则视为同一条事件。

- 云服务：CES（CES）
- 接口版本：v1
- 请求方式：`POST /V1.0/{{project_id}}/events`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --[N].detail.content
    optional    string    body    **参数解释**：
    事件内容
    **约束限制**：
    不涉及。
    **取值范围**：
    长度为[0,4096]个字符。
    **默认取值**：
    不涉及。
  --[N].detail.dimensions.[N].name
    optional    string    body    **参数解释**
    资源维度，如：弹性云服务器，则维度为instance_id；目前最大支持4个维度，各服务资源的维度名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。
    **约束限制**
    不涉及
    **取值范围**
    由字母开头，后面可以包含字母、数字、_或-，长度为[1,32]个字符
    **默认取值**
    不涉及
  --[N].detail.dimensions.[N].value
    optional    string    body    **参数解释**
    资源维度值，为资源的实例ID，如：4270ff17-aba3-4138-89fa-820594c39755。
    **约束限制**
    不涉及
    **取值范围**
    长度为[1,256]个字符
    **默认取值**
    不涉及
  --[N].detail.event_level
    optional    string    body    **参数解释**：
    事件级别。
    **约束限制**：
    不涉及。
    **取值范围**：
    枚举类型：Critical, Major, Minor, Info。
    - Critical: 紧急
    - Major: 重要
    - Minor: 次要
    - Info: 提示
    **默认取值**：
    不涉及。
  --[N].detail.event_state
    optional    string    body    **参数解释**：
    事件状态。
    **约束限制**：
    不涉及。
    **取值范围**：
    枚举类型。
    - normal：正常发生
    - warning：异常
    - incident：严重
    **默认取值**：
    不涉及。
  --[N].detail.event_type
    optional    string    body    **参数解释**：
    事件类型。
    **约束限制**：
    EVENT.SYS为系统事件，用户自己不能上报系统事件，只能传EVENT.CUSTOM。
    **取值范围**：
    枚举类型，EVENT.SYS或EVENT.CUSTOM。
    - EVENT.SYS：系统事件
    - EVENT.CUSTOM：自定义事件
    **默认取值**：
    不涉及。
  --[N].detail.event_user
    optional    string    body    **参数解释**：
    事件用户。
    **约束限制**：
    不涉及。
    **取值范围**：
    支持字母 数字_ -/空格 ，长度为[0,64]个字符。
    **默认取值**：
    不涉及。
  --[N].detail.group_id
    optional    string    body    **参数解释**：
    所属分组。
    资源分组对应的ID，必须是已存在的分组ID。
    分组ID查询方法：
    1.登录管理控制台。
    2.单击“云监控服务”。
    3.单击页面左侧的“资源分组”。
    在名称/ID列获取具体资源分组ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    长度只能为24个字符。
    **默认取值**：
    不涉及。
  --[N].detail.resource_id
    optional    string    body    **参数解释**：
    资源ID。
    资源ID的查询方法：
    1.登录管理控制台。
    2.单击“计算 > 弹性云服务器”。
    在资源概览页可获取具体资源ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    支持字母、数字、下划线（_）、中划线（-）和冒号（:），最大长度128个字符。例如，6a69bf28-ee62-49f3-9785-845dacd799ec。
    **默认取值**：
    不涉及。
  --[N].detail.resource_name
    optional    string    body    **参数解释**：
    资源名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    支持字母 中文 数字@_ -. ，最大长度128个字符。
    **默认取值**：
    不涉及。
  --[N].detail.sub_event_type
    optional    string    body    **参数解释**：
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
  --[N].event_name
    optional    string    body    **参数解释**：
    事件名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    必须以字母开头，只能包含0-9/a-z/A-Z/_，长度为[1,64]个字符。
    **默认取值**：
    不涉及。
  --[N].event_source
    optional    string    body    **参数解释**：
    事件来源。
    **约束限制**：
    不涉及。
    **取值范围**：
    格式为service.item，根据实际情况自定义配置。
    service和item必须是字符串，必须以字母开头，只能包含0-9/a-z/A-Z/_，service.item，长度为[3,32]个字符。
    **默认取值**：
    不涉及。
  --[N].time
    optional    integer    body    **参数解释**：
    事件发生时间。UNIX时间戳，单位毫秒。
    **约束限制**：
    因为客户端到服务器端有延时，因此插入数据的时间戳应该在[当前时间-1小时+10秒，当前时间+10分钟-10秒]区间内，保证到达服务器时不会因为传输时延造成数据不能插入数据库。
    **取值范围**：
    插入数据的时间戳应该在[当前时间-1小时+10秒，当前时间+10分钟-10秒]区间内。
    **默认取值**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CES CreateEvents/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES CreateEvents/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "detail": {
      "content": "string",
      "dimensions": [
        {
          "name": "string",
          "value": "string"
        }
      ],
      "event_level": "Critical",
      "event_state": "normal",
      "event_type": "EVENT.SYS",
      "event_user": "string",
      "group_id": "string",
      "resource_id": "string",
      "resource_name": "string",
      "sub_event_type": "SUB_EVENT.OPS"
    },
    "event_name": "string",
    "event_source": "string",
    "time": 0
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CES CreateEvents/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  [N].event_id
    string    **参数解释**：
    事件ID。
    **取值范围**：
    不涉及。
  [N].event_name
    string    **参数解释**：
    事件名称。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
[
  {
    "event_id": "evdgiqwgedkkcvhdjcdu346",
    "event_name": "systemInvaded"
  },
  {
    "event_id": "evdgiqwgedkkcvhdjcdu347",
    "event_name": "systemParalysis"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
