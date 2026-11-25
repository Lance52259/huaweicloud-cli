# ShowLockWaitSession

根据节点ID和会话ID查询锁等待会话信息。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/nodes/{{node_id}}/process/lock-wait`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB ShowLockWaitSession --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowLockWaitSession --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDB ShowLockWaitSession --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
