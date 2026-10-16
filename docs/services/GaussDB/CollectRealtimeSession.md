# CollectRealtimeSession

收集目标实例截止当前时间点的实时会话信息。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/nodes/{{node_id}}/realtime-session`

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
    
    **默认取值**：
    
    en-us。
  --instance_id
    required    string    path    参数解释：
    
    实例ID，此参数是实例的唯一标识。
    
    获取方法请参见[查询实例列表](https://support.huaweicloud.com/api-taurusdb/ShowMysqlInstanceList.html)。
    
    约束限制：
    
    不涉及。
    
    取值范围：
    
    只能由英文字母、数字组成，后缀为in07，长度为36个字符。
    
    默认取值：
    
    不涉及。
  --node_id
    required    string    path    **参数解释**：
    
    节点ID。
    获取方法请参见[查询实例详情信息](https://support.huaweicloud.com/api-taurusdb/ShowGaussMySqlInstanceInfoUnifyStatus.html)。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，前面为UUID，后缀为no07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --command
    optional    string    body    **参数解释**：
    
    实时会话的命令类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - Sleep：空闲连接，无任何操作。
    - Query：正在执行查询。
    - Connect：建立连接。
    - Init DB：切换数据库。
    - Field List：获取表字段列表。
    - Processlist：查看会话列表。
    
    **默认取值**：
    
    不涉及。
  --db
    optional    string    body    **参数解释**：
    
    实时会话的数据库。
    获取方法请参见[查询数据库用户](https://support.huaweicloud.com/api-taurusdb/ListGaussMySqlDatabaseUser.html)。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --filter
    optional    string    body    **参数解释**：
    
    需要收集的实时会话类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - slow：慢会话。
    - active：活跃会话。
    - total：会话总数。
    - long：长事务会话。
    
    **默认取值**：
    
    total。
  --host
    optional    string    body    **参数解释**：
    
    实时会话的主机。
    获取方法请参见[查询数据库用户](https://support.huaweicloud.com/api-taurusdb/ListGaussMySqlDatabaseUser.html)。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --slow_process_threshold
    optional    integer    body    **参数解释**：
    
    慢会话阈值，单位是秒。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    1-86400。
    
    **默认取值**：
    
    10。
  --sort_dir
    optional    string    body    **参数解释**：
    
    实时会话的排序方向。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - desc：降序排列。
    - asc：升序排列。
    
    **默认取值**：
    
    asc。
  --sort_key
    optional    string    body    **参数解释**：
    
    实时会话的排序列。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - id：会话ID。
    - state_duration：状态持续时间。
    - trx_executed_time：事务持续时间。
    - trx_id：事务ID。
    - trx_lock_duration：事务锁等待时长。
    - trx_lock_rows：事务锁定行数。
    - trx_lock_tables：事务锁定表数量。
    - trx_update_rows：事务更新行数。
    
    **默认取值**：
    
    id。
  --sql_key
    optional    string    body    **参数解释**：
    
    实时会话的SQL语句。
    您可以通过登录管理控制台，选择智能DBA助手下的实时会话，在会话列表中获取。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --user
    optional    string    body    **参数解释**：
    
    实时会话的用户。
    获取方法请参见[查询数据库用户](https://support.huaweicloud.com/api-taurusdb/ListGaussMySqlDatabaseUser.html)。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDB CollectRealtimeSession --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB CollectRealtimeSession --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "command": "value",
    "db": "value",
    "filter": "value",
    "host": "value",
    "slow_process_threshold": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "sql_key": "value",
    "user": "value"
  },
  "path": {
    "instance_id": "value",
    "node_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB CollectRealtimeSession --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  request_id
    string    **参数解释**：
    
    收集全部实时会话信息的任务ID。
    
    **取值范围**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "request_id": "realtime_session-300d998f-9b07-40b5-957f-f69dfa2e22f4-225b"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
