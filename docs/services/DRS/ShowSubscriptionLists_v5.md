# ShowSubscriptionLists

查询订阅任务列表，可以根据企业项目，引擎类型，网络类型，任务状态，任务名称，任务ID进行查询。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/subscriptions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --limit
    optional    integer    query    查询返回记录的数量限制，默认为10。
  --offset
    optional    integer    query    偏移量，表示查询该偏移量后面的记录，默认为0。
  --job_type
    required    string    body    任务场景
  --begin_at
    optional    string    body    消费时间
  --description
    optional    string    body    描述
  --engine_type
    optional    string    body    引擎类型。
  --enterprise_project_id
    optional    string    body    企业项目ID。 缺省值：""，表示查询所有企业项目任务。
  --instance_ids.[N]
    optional    array<string>    body    数据库实例ID列表，最多支持10个。
  --instance_ip
    optional    string    body    数据库实例IP
  --is_billing
    optional    boolean    body    计费模式，包括是、否以及全部三种情况，不填默认为全部
  --name
    optional    string    body    任务ID或名称。
  --net_type
    optional    string    body    网络类型。
  --service_name
    optional    string    body    服务名称
  --sort_dir
    optional    string    body    降序或升序（分别对应desc和asc，默认为“desc”）。
  --sort_key
    optional    string    body    返回结果按该关键字排序，默认为“create_time”。
  --status
    optional    string    body    任务状态。
  --tags.{*}
    optional    string    body    标签
```

## 请求示例

1. 执行 `hcloud DRS ShowSubscriptionLists/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ShowSubscriptionLists/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "begin_at": "value",
    "description": "value",
    "engine_type": "value",
    "enterprise_project_id": "value",
    "instance_ids": [
      {}
    ],
    "instance_ip": "value",
    "is_billing": true,
    "job_type": "value",
    "name": "value",
    "net_type": "value",
    "service_name": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value",
    "tags": {
      "{*}": "value"
    }
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DRS ShowSubscriptionLists/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    **参数解释**：
    
    列表中的项目总数，与分页无关。表示满足查询条件的记录总数量，用于分页计算。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  jobs.id
    string    任务ID。
  jobs.name
    string    任务名称。
  jobs.status
    string    任务状态。
  jobs.create_time
    string    任务创建时间。
  jobs.begin_time
    string    消费开始时间。
  jobs.description
    string    任务描述。
  jobs.now_time
    string    当前时间。
  jobs.job_action.available_actions.[N]
    array<string>    **参数解释**：
    
    任务当前可执行的操作命令集合，表示该任务当前允许进行的操作。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - CREATE：创建任务
    - CHOOSE_OBJECT：选择对象，任务增量中再编辑
    - PRE_CHECK：预检查
    - CHANGE_MODE：修改任务模式
    - FREE_RESOURCE：释放资源
    - MODIFY_DB_CONFIG：修改数据库配置
    - RESET_DB_PWD：重置数据库密码（源库、目标库）
    - MODIFY_CONFIGURATION：修改任务配置
    - PAUSE：暂停任务
    - START：启动任务
    - CHANGE：修改任务
    - RETRY：重试任务
    - RESET：重置任务
    - DELETE：删除任务
    - QUERY_PRE_CHECK：预检查
    - SWITCH_OVER：容灾倒换
    - START_INCR：CASSANDRA启动增量任务
    - MODIFY_TASK_NUMBER：CASSANDRA修改线程数配置
    - CONTINUE_JOB：oracle-GaussDB分布式:启动失败或者停止的任务
    - STOP_JOB：oracle-GaussDB分布式:停止任务
    - CONTINUE_CAPTURE：启动抓取
    - STOP_CAPTURE：停止抓取
    - CONTINUE_APPLY：启动回放
    - STOP_APPLY：停止回放
    - PAY_ORDER：包年包月支付订单
    - UNSUBSCRIBE：包年包月退订
    - TO_PERIOD：转包周期
    - TO_RENEW：包周期续费
    - ORDER_INFO：订单详情
    - CHANGE_FLAVOR：规格变更
    - CLONE：克隆任务
    
    **默认取值**：
    
    不涉及
  jobs.job_action.unavailable_actions.[N]
    array<string>    **参数解释**：
    
    任务当前不可执行的操作命令集合，表示该任务当前不允许进行的操作。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - CREATE：创建任务
    - CHOOSE_OBJECT：选择对象，任务增量中再编辑
    - PRE_CHECK：预检查
    - CHANGE_MODE：修改任务模式
    - FREE_RESOURCE：释放资源
    - MODIFY_DB_CONFIG：修改数据库配置
    - RESET_DB_PWD：重置数据库密码（源库、目标库）
    - MODIFY_CONFIGURATION：修改任务配置
    - PAUSE：暂停任务
    - START：启动任务
    - CHANGE：修改任务
    - RETRY：重试任务
    - RESET：重置任务
    - DELETE：删除任务
    - QUERY_PRE_CHECK：预检查
    - SWITCH_OVER：容灾倒换
    - START_INCR：CASSANDRA启动增量任务
    - MODIFY_TASK_NUMBER：CASSANDRA修改线程数配置
    - CONTINUE_JOB：oracle-GaussDB分布式:启动失败或者停止的任务
    - STOP_JOB：oracle-GaussDB分布式:停止任务
    - CONTINUE_CAPTURE：启动抓取
    - STOP_CAPTURE：停止抓取
    - CONTINUE_APPLY：启动回放
    - STOP_APPLY：停止回放
    - PAY_ORDER：包年包月支付订单
    - UNSUBSCRIBE：包年包月退订
    - TO_PERIOD：转包周期
    - TO_RENEW：包周期续费
    - ORDER_INFO：订单详情
    - CHANGE_FLAVOR：规格变更
    - CLONE：克隆任务
    
    **默认取值**：
    
    不涉及
  jobs.job_action.current_action
    string    **参数解释**：
    
    任务当前正在执行的操作命令。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - API_CONFIGURATION_ACTION：OPEN API配置中的任务能调用
    - CHANGE：修改任务
    - CHANGE_MODE：修改任务模式
    - CHOOSE_OBJECT：选择对象
    - CLONE：克隆任务
    - CONTINUE_APPLY：启动回放，Oracle同步到GaussDB分布式适用
    - CONTINUE_CAPTURE：启动抓取，Oracle同步到GaussDB分布式适用
    - CONTINUE_JOB：启动失败或者停止的任务，Oracle同步到GaussDB分布式适用
    - CREATE：创建任务
    - DELETE：删除任务
    - FREE_RESOURCE：释放资源
    - JUMP_RETRY：跳跃续传任务
    - MODIFY_CONFIGURATION：修改任务配置
    - MODIFY_DB_CONFIG：修改数据库配置
    - MODIFY_TASK_NUMBER：修改线程数配置
    - NODE_FLAVOR_MODIFY：规格变更
    - ORDER_INFO：订单详情
    - PAUSE：暂停任务
    - PAY_ORDER：包年/包月支付订单
    - PRE_CHECK：预检查
    - QUERY_PRE_CHECK：查询预检查结果
    - RESET：重置任务
    - RESET_DB_PWD：重置数据库密码（源库、目标库）
    - RETRY：重试任务
    - START：启动任务
    - START_INCR：启动增量任务
    - STOP_APPLY：停止回放，Oracle同步到GaussDB分布式适用
    - STOP_CAPTURE：停止抓取，Oracle同步到GaussDB分布式适用
    - STOP_JOB：停止任务，Oracle同步到GaussDB分布式适用
    - SWITCH_OVER：灾备倒换
    - TO_PERIOD：转包年/包月任务
    - TO_RENEW：包年/包月任务续费
    - UNSUBSCRIBE：包年/包月任务退订
    
    **默认取值**：
    
    不涉及
  jobs.enterprise_project_id
    string    企业项目ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "begin_time": null,
      "create_time": "1764225816102",
      "description": null,
      "enterprise_project_id": "0",
      "id": "a24fd980-92cb-4fbb-ab0a-34815115b14d",
      "job_action": {
        "available_actions": [
          "FREE_RESOURCE",
          "PRE_CHECK",
          "MODIFY_CONFIGURATION",
          "CHANGE"
        ],
        "current_action": null,
        "unavailable_actions": [
          "CREATE",
          "START",
          "CHOOSE_OBJECT",
          "RETRY",
          "RESET",
          "DELETE",
          "QUERY_PRE_CHECK",
          "CHANGE_MODE",
          "MODIFY_DB_CONFIG",
          "SWITCH_OVER",
          "RESET_DB_PWD",
          "PAUSE",
          "JUMP_RETRY",
          "START_INCR",
          "MODIFY_TASK_NUMBER",
          "CONTINUE_JOB",
          "STOP_JOB",
          "CONTINUE_CAPTURE",
          "STOP_CAPTURE",
          "CONTINUE_APPLY",
          "API_CONFIGURATION_ACTION",
          "STOP_APPLY",
          "PAY_ORDER",
          "UNSUBSCRIBE",
          "TO_PERIOD",
          "TO_RENEW",
          "ORDER_INFO",
          "CLONE"
        ]
      },
      "name": "DRS-4885",
      "now_time": "1764300104574",
      "status": "CONFIGURATION"
    },
    {
      "begin_time": "1758859045000",
      "create_time": "1758857715673",
      "description": "RDS实例名称：Auto-Single-src-57-dr-1",
      "enterprise_project_id": "0",
      "id": "09f1b3a6-e69f-4f07-aad9-1dd6b40b0d87",
      "job_action": {
        "available_actions": [
          "FREE_RESOURCE",
          "PRE_CHECK",
          "MODIFY_CONFIGURATION",
          "CHANGE"
        ],
        "current_action": null,
        "unavailable_actions": [
          "CREATE",
          "START",
          "CHOOSE_OBJECT",
          "RETRY",
          "RESET",
          "DELETE",
          "QUERY_PRE_CHECK",
          "CHANGE_MODE",
          "MODIFY_DB_CONFIG",
          "SWITCH_OVER",
          "RESET_DB_PWD",
          "PAUSE",
          "JUMP_RETRY",
          "START_INCR",
          "MODIFY_TASK_NUMBER",
          "CONTINUE_JOB",
          "STOP_JOB",
          "CONTINUE_CAPTURE",
          "STOP_CAPTURE",
          "CONTINUE_APPLY",
          "API_CONFIGURATION_ACTION",
          "STOP_APPLY",
          "PAY_ORDER",
          "UNSUBSCRIBE",
          "TO_PERIOD",
          "TO_RENEW",
          "ORDER_INFO",
          "CLONE"
        ]
      },
      "name": "DRS-8845",
      "now_time": "1764300104574",
      "status": "STARTJOBING"
    }
  ],
  "total_count": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
