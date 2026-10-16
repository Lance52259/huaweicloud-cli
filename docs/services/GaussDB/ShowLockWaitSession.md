# ShowLockWaitSession

根据节点ID和会话ID查询锁等待会话信息。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/nodes/{{node_id}}/process/lock-wait`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - en-us
    - zh-cn
    
    **默认值**：
    
    en-us。
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    获取方法请参见[查询实例列表](https://support.huaweicloud.com/api-taurusdb/ListGaussMySqlInstancesUnifyStatus.html)。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --node_id
    required    string    path    **参数解释**：
    点ID。
    
    获取方法请参见[查询实例详情信息](https://support.huaweicloud.com/api-taurusdb/ShowGaussMySqlInstanceInfoUnifyStatus.html)。
    **约束限制**：
    不涉及。
    **取值范围**：
    只能由英文字母、数字组成，且长度为36个字符。
    **默认值**：
    不涉及。
  --pid
    required    integer    query    **参数解释**：
    会话进程ID。
    
    获取方法请参见[查询节点用户会话线程](https://support.huaweicloud.com/api-taurusdb/ListTaurusDbNodeProcesses.html)。
    
    **约束限制**：
    不能为空。
    **取值范围**：
    正整数。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDB ShowLockWaitSession --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowLockWaitSession --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "node_id": "value",
    "project_id": "value"
  },
  "query": {
    "pid": 1
  }
}
```

```bash
hcloud GaussDB ShowLockWaitSession --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  abnormal_root_cause.abnormal_type
    string    **参数解释**：
    异常类型。
    **取值范围**：
    LOCK_WAIT：锁等待。
  abnormal_root_cause.lock_root_cause.locked_pid
    integer    **参数解释**：
    被锁会话ID。
    **取值范围**：
    不涉及。
  abnormal_root_cause.lock_root_cause.locked_sql
    string    **参数解释**：
    被锁会话当前执行的SQL。
    **取值范围**：
    不涉及。
  abnormal_root_cause.lock_root_cause.wait_seconds
    integer    **参数解释**：
    等待持续时间（秒）。
    **取值范围**：
    不涉及。
  abnormal_root_cause.lock_root_cause.lock_db
    string    **参数解释**：
    锁所在数据库。
    **取值范围**：
    不涉及。
  abnormal_root_cause.lock_root_cause.lock_table
    string    **参数解释**：
    锁所在表。
    **取值范围**：
    不涉及。
  abnormal_root_cause.lock_root_cause.lock_index
    string    **参数解释**：
    锁所在索引。
    **取值范围**：
    不涉及。
  abnormal_root_cause.lock_root_cause.lock_mode
    string    **参数解释**：
    锁模式。
    **取值范围**：
    - IX：表级排他锁。
    - X,REC_NOT_GAP：排他记录锁。
    - X,GAP：间隙锁。
    - X：行级排他锁。
  abnormal_root_cause.lock_root_cause.lock_data
    string    **参数解释**：
    锁住的具体数据行的标识。
    **取值范围**：
    不涉及。
  abnormal_root_cause.lock_root_cause.blocker_pid
    integer    **参数解释**：
    阻塞源会话ID。
    **取值范围**：
    不涉及。
  abnormal_root_cause.lock_root_cause.blocker_state
    string    **参数解释**：
    阻塞源事务状态。
    **取值范围**：
    - RUNNING：运行中。
    - LOCK WAIT：锁等待。
    - ROLLING BACK：回滚中。
    - COMMITTING：提交中。
  abnormal_root_cause.lock_root_cause.blocker_age
    integer    **参数解释**：
    阻塞源事务持续时间（秒）。
    **取值范围**：
    不涉及。
  abnormal_root_cause.lock_root_cause.blocker_rows_locked
    integer    **参数解释**：
    阻塞源锁定的行数。
    **取值范围**：
    不涉及。
  abnormal_root_cause.lock_root_cause.blocker_rows_modified
    integer    **参数解释**：
    阻塞源修改的行数。
    **取值范围**：
    不涉及。
  abnormal_root_cause.lock_root_cause.blocker_current_sql.[N]
    array<string>    **参数解释**：
    阻塞源当前执行的SQL列表。
  abnormal_root_cause.lock_root_cause.blocker_host
    string    **参数解释**：
    阻塞源主机。
    **取值范围**：
    不涉及。
  abnormal_root_cause.lock_root_cause.blocker_command
    string    **参数解释**：
    阻塞源命令。
    **取值范围**：
    不涉及。
  abnormal_root_cause.lock_root_cause.blocker_thread_id
    integer    **参数解释**：
    阻塞源线程ID。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "abnormal_root_cause": {
    "abnormal_type": "LOCK_WAIT",
    "lock_root_cause": {
      "blocker_age": 300,
      "blocker_command": "Sleep",
      "blocker_current_sql": [
        "UPDATE t_lock_test SET val = 'middle' WHERE id = 3"
      ],
      "blocker_host": "192.168.1.100:54321",
      "blocker_pid": 4834469,
      "blocker_rows_locked": 20,
      "blocker_rows_modified": 1,
      "blocker_state": "LOCK WAIT",
      "blocker_thread_id": 20,
      "lock_data": "12",
      "lock_db": "test",
      "lock_index": "30",
      "lock_mode": "X,REC_NOT_GAP",
      "lock_table": "table1",
      "locked_pid": 483563,
      "locked_sql": "UPDATE t_lock_test SET val = 'leaf' WHERE id = 2",
      "wait_seconds": 20
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
