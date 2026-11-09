# UpdatePlaybookVersion

更新剧本版本

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks/versions/{{version_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --version_id
    required    string    path    剧本版本ID
  --workspace_id
    required    string    path    工作空间ID
  --action_strategy
    optional    string    body    执行策略. 目前仅支持异步并发执行，对应值为ASYNC
  --actions.[N].action_id
    optional    string    body    剧本动作ID
  --actions.[N].action_type
    optional    string    body    **参数解释：**
    动作类型
    - AOP_WORKFLOW    流程
    
    **约束限制：**
    不涉及
    **取值范围：**
    - AOP_WORKFLOW
    
    **默认取值：**
    AOP_WORKFLOW
  --actions.[N].description
    optional    string    body    描述
  --actions.[N].name
    optional    string    body    名称
  --actions.[N].sort_order
    optional    string    body    排序方式
  --dataclass_id
    optional    string    body    数据类ID
  --dataobject_create
    optional    boolean    body    数据对象是否创建时触发剧本
  --dataobject_delete
    optional    boolean    body    数据对象是否删除时触发剧本
  --dataobject_update
    optional    boolean    body    数据对象是否更新时触发剧本
  --description
    optional    string    body    描述
  --enabled
    optional    boolean    body    是否激活。(false:未激活, true:已激活)
  --playbook_id
    optional    string    body    剧本ID
  --rule.rule.conditions.[N].data.[N]
    optional    array<string>    body    条件表达式数据
  --rule.rule.conditions.[N].detail
    optional    string    body    条件详情
  --rule.rule.conditions.[N].name
    optional    string    body    条件名称
  --rule.rule.cron
    optional    string    body    Cron 表达式（定时任务）。定时触发剧本必填
  --rule.rule.end_time
    optional    string    body    定时结束时间。定时触发剧本必填
  --rule.rule.end_type
    optional    string    body    **参数解释：**
    剧本结束执行类型
    - FOREVER 一直执行
    - CUSTOM 自定义结束时间
    
    **约束限制：**
    定时触发剧本必填
    **取值范围：**
    - FOREVER
    - CUSTOM
    
    **默认取值：**
    无
  --rule.rule.execution_type
    optional    string    body    **参数解释：**
    执行队列类型
    - PARALLEL 新任务与之前任务并行
    - SERIAL_WAIT 不发起新任务
    
    **约束限制：**
    定时触发剧本必填
    **取值范围：**
    - PARALLEL
    - SERIAL_WAIT
    
    **默认取值：**
    无
  --rule.rule.expression_type
    optional    string    body    **参数解释：**
    表达式类型
    - common  通用表达式
    
    **约束限制：**
    事件触发剧本必填
    **取值范围：**
    - common
    
    **默认取值：**
    common
  --rule.rule.logics.[N]
    optional    array<string>    body    表达式类型。默认为common,事件触发剧本必填
  --rule.rule.only_once
    optional    boolean    body    是否只执行一次。定时触发剧本必填
  --rule.rule.repeat_range
    optional    string    body    执行时间段 2021-01-30T23:00:00Z+0800。定时触发剧本必填
  --rule.rule.schedule_type
    optional    string    body    **参数解释：**
    定时重复类型(second--秒, hour--小时,day--天，week-周)。
    - second  秒
    - hour 小时
    - day 天
    - week 周
    
    **约束限制：**
    定时触发剧本必填
    **取值范围：**
    - second
    - hour
    - day
    - week
    
    **默认取值：**
    无
  --rule.rule.start_time
    optional    string    body    定时开始时间。定时触发剧本必填
  --rule.rule.start_type
    optional    string    body    **参数解释：**
    剧本开始执行类型
    - IMMEDIATELY 创建完成立即执行
    - CUSTOM 自定义执行时间
    
    **约束限制：**
    定时触发剧本必填
    **取值范围：**
    - IMMEDIATELY
    - CUSTOM
    
    **默认取值：**
    无
  --rule_enable
    optional    boolean    body    是否启用触发条件过滤器
  --rule_id
    optional    string    body    规则ID
  --status
    optional    string    body    状态(APPROVING:审核中，EDITING-编辑中，UNPASSED-审核未通过，PUBLISHED-已发布)
  --trigger_type
    optional    string    body    触发方式. EVENT--事件触发, TIMER--定时触发
  --workspace_id
    optional    string    body    工作空间ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster UpdatePlaybookVersion/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster UpdatePlaybookVersion/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action_strategy": "ASYNC",
    "actions": [
      {
        "action_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "action_type": "AOP_WORKFLOW",
        "description": "This is a description.",
        "name": "名称",
        "sort_order": "string"
      }
    ],
    "dataclass_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "dataobject_create": true,
    "dataobject_delete": true,
    "dataobject_update": true,
    "description": "This is a description.",
    "enabled": true,
    "playbook_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "rule": {
      "rule": {
        "conditions": [
          {
            "data": [
              {}
            ],
            "detail": "Funcion : XXX",
            "name": "logic1"
          }
        ],
        "cron": "*/5 * * * * ?",
        "end_time": "2021-01-30T23:00:00Z+0800",
        "end_type": "FOREVER",
        "execution_type": "PARALLEL",
        "expression_type": "common",
        "logics": [
          {}
        ],
        "only_once": false,
        "repeat_range": "2021-01-30T23:00:00Z+0800~2021-01-30T23:00:00Z+0800",
        "schedule_type": "second",
        "start_time": "2021-01-30T23:00:00Z+0800",
        "start_type": "IMMEDIATELY"
      }
    },
    "rule_enable": true,
    "rule_id": "4185bbd2-9d18-4362-92cb-46df0b24fe4e",
    "status": "UNPASSED",
    "trigger_type": "event",
    "workspace_id": "string"
  },
  "path": {
    "project_id": "value",
    "version_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster UpdatePlaybookVersion/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  message
    string    错误信息
  data.id
    string    剧本版本ID
  data.description
    string    描述
  data.create_time
    string    创建时间
  data.update_time
    string    更新时间
  data.project_id
    string    项目ID
  data.creator_id
    string    创建者ID
  data.modifier_id
    string    修改者ID
  data.playbook_id
    string    剧本ID
  data.version
    string    版本号
  data.enabled
    boolean    是否启用。（true--已启用，false-未启用）
  data.status
    string    剧本版本状态，编辑中：EDITING 审核中：APPROVING 不通过：UNPASSED 已发布：PUBLISHED
  data.action_strategy
    string    执行策略. 目前仅支持异步并发执行，对应值为ASYNC
  data.actions.[N].id
    string    剧本流程动作ID
  data.actions.[N].name
    string    流程动作名称
  data.actions.[N].description
    string    描述
  data.actions.[N].action_type
    string    **参数解释：**
    动作类型
    - AOP_WORKFLOW    流程
    
    **约束限制：**
    不涉及
    **取值范围：**
    - AOP_WORKFLOW
    
    **默认取值：**
    AOP_WORKFLOW
  data.actions.[N].action_id
    string    流程ID
  data.actions.[N].playbook_id
    string    剧本ID
  data.actions.[N].playbook_version_id
    string    剧本版本ID
  data.actions.[N].project_id
    string    项目ID
  data.rule_enable
    boolean    是否启用触发条件过滤器
  data.rules.id
    string    规则ID
  data.rules.project_id
    string    项目ID
  data.rules.rule
    string    触发规则
  data.dataclass_id
    string    数据类ID
  data.trigger_type
    string    剧本触发方式(EVENT--事件触发，TIMER--定时触发)
  data.dataobject_create
    boolean    标识数据对象是否创建时触发剧本
  data.dataobject_update
    boolean    标识数据对象是否更新时触发剧本
  data.dataobject_delete
    boolean    标识数据对象是否删除时触发剧本
  data.version_type
    integer    版本类型(0--草稿版本，1--正式版本)
  data.rule_id
    string    过滤规则ID
  data.dataclass_name
    string    数据类名称
  data.approve_name
    string    审核者
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": 0,
  "data": {
    "action_strategy": "sync",
    "actions": [
      {
        "action_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "action_type": "Workflow",
        "description": "This is a description.",
        "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "name": "name",
        "playbook_id": "string",
        "playbook_version_id": "string",
        "project_id": "string"
      }
    ],
    "approve_name": "string",
    "create_time": "2021-01-30T23:00:00Z+0800",
    "creator_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "dataclass_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "dataclass_name": "string",
    "dataobject_create": true,
    "dataobject_delete": true,
    "dataobject_update": true,
    "description": "This is a description.",
    "enabled": true,
    "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "modifier_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "playbook_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "rule_enable": true,
    "rule_id": "string",
    "rules": {
      "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "rule": "909494e3-558e-46b6-a9eb-07a8e18ca62f"
    },
    "status": "editing",
    "trigger_type": "event",
    "update_time": "2021-01-30T23:00:00Z+0800",
    "version": "v1.1.1",
    "version_type": 1
  },
  "message": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
