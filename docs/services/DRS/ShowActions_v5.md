# ShowActions

获取指定任务允许、不允许、当前操作信息。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/jobs/{{job_id}}/actions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --job_id
    required    string    path    任务ID。
```

## 请求示例

```bash
hcloud DRS ShowActions/v5 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_action.available_actions.[N]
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
  job_action.unavailable_actions.[N]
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
  job_action.current_action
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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_action": {
    "available_actions": [
      "CREATE",
      "CHOOSE_OBJECT",
      "PRE_CHECK"
    ],
    "current_action": "SWITCH_OVER",
    "unavailable_actions": [
      "START",
      "QUICK_START",
      "CHANGE",
      "RETRY"
    ]
  }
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
