# ListSqlTrace

要用于查询SQL某次执行（对应归一化SQL ID和唯一SQL ID传值）过程中的全部链路信息，包含各个阶段的多维度耗时统计。对于分布式版实例，可查询对应SQL的完整执行链路，包含CN和DN上SQL语句的耗时分析。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/full-sql/sql-trace`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
    - zh-cn 
    - en-us
    
    **默认取值**:
    en-us
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --sql_exec_id
    optional    string    query    **参数解释**:
    唯一SQL ID，对应内核字段：debug_query_id。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --sql_id
    optional    string    query    **参数解释**:
    归一化SQL ID，对应内核字段：unique_sql_id。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --trace_id
    optional    string    query    **参数解释**:
    链路ID，对应内核字段：trace_id。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --transaction_id
    optional    string    query    **参数解释**:
    事务ID，对应内核字段：transaction_id。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ListSqlTrace --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListSqlTrace --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "sql_exec_id": "value",
    "sql_id": "value",
    "trace_id": "value",
    "transaction_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ListSqlTrace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].component_id
    string    **参数解释**:
    组件ID。
    **取值范围**:
    不涉及。
  [N].node_id
    string    **参数解释**:
    节点ID。
    **取值范围**:
    不涉及。
  [N].transaction_id
    string    **参数解释**:
    事务ID。
    **取值范围**:
    不涉及。
  [N].sql_id
    string    **参数解释**:
    归一化SQL ID。
    **取值范围**:
    不涉及。
  [N].sql_exec_id
    string    **参数解释**:
    唯一SQL ID。
    **取值范围**:
    不涉及。
  [N].db_name
    string    **参数解释**:
    数据库名称。
    **取值范围**:
    不涉及。
  [N].schema_name
    string    **参数解释**:
    schema名称。
    **取值范围**:
    不涉及。
  [N].start_time
    string    **参数解释**:
    语句启动的时间，格式为“yyyy-mm-ddThh:mm: ssssssZ”。 其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
    **取值范围**:
    不涉及。
  [N].finish_time
    string    **参数解释**:
    语句结束的时间，格式为“yyyy-mm-ddThh:mm: ssssssZ”。 其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
    **取值范围**:
    不涉及。
  [N].all_time
    integer    **参数解释**:
    执行总耗时（单位：微秒）。
    **取值范围**:
    不涉及。
  [N].user_name
    string    **参数解释**:
    用户名。
    **取值范围**:
    不涉及。
  [N].client_addr
    string    **参数解释**:
    用户发起的请求的客户端地址。
    **取值范围**:
    不涉及。
  [N].client_port
    integer    **参数解释**:
    用户发起的请求的客户端端口。
    **取值范围**:
    不涉及。
  [N].trace_id
    string    **参数解释**:
    驱动传入的trace id，与应用的一次请求相关联。
    **取值范围**:
    不涉及。
  [N].application_name
    string    **参数解释**:
    用户发起的请求的应用程序名称。
    **取值范围**:
    不涉及。
  [N].session_id
    string    **参数解释**:
    用户session id。
    **取值范围**:
    不涉及。
  [N].is_slow_sql
    boolean    **参数解释**:
    该SQL是否为slow SQL。
    **取值范围**:
    不涉及。
  [N].execution_time_details.resource_time.all_time
    integer    **参数解释**:
    总耗时（单位：微秒）。
    **取值范围**:
    不涉及。
  [N].execution_time_details.resource_time.resource_time_details.cpu_time
    integer    **参数解释**:
    CPU时间（单位：微秒）。
    **取值范围**:
    不涉及。
  [N].execution_time_details.resource_time.resource_time_details.data_io_time
    integer    **参数解释**:
    IO上的时间花费（单位：微秒）。
    **取值范围**:
    不涉及。
  [N].execution_time_details.resource_time.resource_time_details.other_time
    integer    **参数解释**:
    其余耗时（单位：微秒）。
    **取值范围**:
    不涉及。
  [N].execution_time_details.kernel_time.all_time
    integer    **参数解释**:
    总耗时（单位：微秒）。
    **取值范围**:
    不涉及。
  [N].execution_time_details.kernel_time.kernel_time_details.parse_time
    integer    **参数解释**:
    SQL解析时间（单位：微秒）。
    **取值范围**:
    不涉及。
  [N].execution_time_details.kernel_time.kernel_time_details.rewrite_time
    integer    **参数解释**:
    SQL重写时间（单位：微秒）。
    **取值范围**:
    不涉及。
  [N].execution_time_details.kernel_time.kernel_time_details.plan_time
    integer    **参数解释**:
    SQL生成计划时间（单位：微秒）。
    **取值范围**:
    不涉及。
  [N].execution_time_details.kernel_time.kernel_time_details.execution_time
    integer    **参数解释**:
    执行器内执行时间（单位：微秒）。
    **取值范围**:
    不涉及。
  [N].execution_time_details.kernel_time.kernel_time_details.other_time
    integer    **参数解释**:
    其余耗时（单位：微秒）。
    **取值范围**:
    不涉及。
  [N].execution_time_details.kernel_execution_time.all_time
    integer    **参数解释**:
    总耗时（单位：微秒）。
    **取值范围**:
    不涉及。
  [N].execution_time_details.kernel_execution_time.kernel_execution_time_details.execution_time
    integer    **参数解释**:
    执行器内执行时间（单位：微秒）。
    **取值范围**:
    不涉及。
  [N].execution_time_details.kernel_execution_time.kernel_execution_time_details.other_time
    integer    **参数解释**:
    执行器内执行时间（单位：微秒）。
    **取值范围**:
    不涉及。
  [N].execution_time_details.wait_event_time.code_wait_event_time.all_time
    integer    **参数解释**:
    总耗时（单位：微秒）。
    **取值范围**:
    不涉及。
  [N].execution_time_details.wait_event_time.code_wait_event_time.code_wait_event_time_details.events.[N].event_name
    string    **参数解释**:
    事件名。
    **取值范围**:
    不涉及。
  [N].execution_time_details.wait_event_time.code_wait_event_time.code_wait_event_time_details.events.[N].event_time
    integer    **参数解释**:
    事件耗时（单位：微秒）。
    **取值范围**:
    不涉及。
  [N].execution_time_details.wait_event_time.code_wait_event_time.code_wait_event_time_details.left_time
    integer    **参数解释**:
    其余事件耗时（单位：微秒）。
    **取值范围**:
    不涉及。
  [N].execution_time_details.wait_event_time.code_wait_event_time.code_wait_event_time_details.other_time
    integer    **参数解释**:
    事件外耗时（单位：微秒）。
    **取值范围**:
    不涉及。
  [N].execution_time_details.wait_event_time.resource_wait_event_time.all_time
    integer    **参数解释**:
    总耗时（单位：微秒）。
    **取值范围**:
    不涉及。
  [N].execution_time_details.wait_event_time.resource_wait_event_time.resource_wait_event_time_details.data_io_time.all_time
    integer    **参数解释**:
    总耗时（单位：微秒）。
    **取值范围**:
    不涉及。
  [N].execution_time_details.wait_event_time.resource_wait_event_time.resource_wait_event_time_details.data_io_time.data_io_time_details.events.[N].event_name
    string    **参数解释**:
    事件名。
    **取值范围**:
    不涉及。
  [N].execution_time_details.wait_event_time.resource_wait_event_time.resource_wait_event_time_details.data_io_time.data_io_time_details.events.[N].event_time
    integer    **参数解释**:
    事件耗时（单位：微秒）。
    **取值范围**:
    不涉及。
  [N].execution_time_details.wait_event_time.resource_wait_event_time.resource_wait_event_time_details.data_io_time.data_io_time_details.left_time
    integer    **参数解释**:
    其余事件耗时（单位：微秒）。
    **取值范围**:
    不涉及。
  [N].execution_time_details.wait_event_time.resource_wait_event_time.resource_wait_event_time_details.data_io_time.data_io_time_details.other_time
    integer    **参数解释**:
    事件外耗时（单位：微秒）。
    **取值范围**:
    不涉及。
  [N].execution_time_details.wait_event_time.resource_wait_event_time.resource_wait_event_time_details.lock_time.all_time
    integer    **参数解释**:
    总耗时（单位：微秒）。
    **取值范围**:
    不涉及。
  [N].execution_time_details.wait_event_time.resource_wait_event_time.resource_wait_event_time_details.lock_time.lock_time_details.events.[N].event_name
    string    **参数解释**:
    事件名。
    **取值范围**:
    不涉及。
  [N].execution_time_details.wait_event_time.resource_wait_event_time.resource_wait_event_time_details.lock_time.lock_time_details.events.[N].event_time
    integer    **参数解释**:
    事件耗时（单位：微秒）。
    **取值范围**:
    不涉及。
  [N].execution_time_details.wait_event_time.resource_wait_event_time.resource_wait_event_time_details.lock_time.lock_time_details.left_time
    integer    **参数解释**:
    其余事件耗时（单位：微秒）。
    **取值范围**:
    不涉及。
  [N].execution_time_details.wait_event_time.resource_wait_event_time.resource_wait_event_time_details.lock_time.lock_time_details.other_time
    integer    **参数解释**:
    事件外耗时（单位：微秒）。
    **取值范围**:
    不涉及。
  [N].execution_time_details.wait_event_time.resource_wait_event_time.resource_wait_event_time_details.lwlock_time.all_time
    integer    **参数解释**:
    总耗时（单位：微秒）。
    **取值范围**:
    不涉及。
  [N].execution_time_details.wait_event_time.resource_wait_event_time.resource_wait_event_time_details.lwlock_time.lwlock_time_details.events.[N].event_name
    string    **参数解释**:
    事件名。
    **取值范围**:
    不涉及。
  [N].execution_time_details.wait_event_time.resource_wait_event_time.resource_wait_event_time_details.lwlock_time.lwlock_time_details.events.[N].event_time
    integer    **参数解释**:
    事件耗时（单位：微秒）。
    **取值范围**:
    不涉及。
  [N].execution_time_details.wait_event_time.resource_wait_event_time.resource_wait_event_time_details.lwlock_time.lwlock_time_details.left_time
    integer    **参数解释**:
    其余事件耗时（单位：微秒）。
    **取值范围**:
    不涉及。
  [N].execution_time_details.wait_event_time.resource_wait_event_time.resource_wait_event_time_details.lwlock_time.lwlock_time_details.other_time
    integer    **参数解释**:
    事件外耗时（单位：微秒）。
    **取值范围**:
    不涉及。
  [N].execution_time_details.wait_event_time.resource_wait_event_time.other_time
    integer    **参数解释**:
    资源类等待事件外耗时（单位：微秒）。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "all_time": 146,
    "application_name": "app",
    "client_addr": "192.168.1.2",
    "client_port": 54890,
    "component_id": "dn_6001",
    "db_name": "postgres",
    "execution_time_details": {
      "kernel_execution_time": {
        "all_time": 146,
        "kernel_execution_time_details": {
          "execution_time": 10,
          "other_time": 136
        }
      },
      "kernel_time": {
        "all_time": 146,
        "kernel_time_details": {
          "execution_time": 10,
          "other_time": 140,
          "parse_time": 6,
          "plan_time": 0,
          "rewrite_time": 0
        }
      },
      "resource_time": {
        "all_time": 146,
        "resource_time_details": {
          "cpu_time": 115,
          "data_io_time": 0,
          "other_time": 31
        }
      },
      "wait_event_time": {
        "code_wait_event_time": {
          "all_time": 146,
          "code_wait_event_time_details": {
            "events": [
              {
                "event_name": "flush data",
                "event_time": 27
              },
              {
                "event_name": "wait xact commit command",
                "event_time": 10
              },
              {
                "event_name": "wait xact start command",
                "event_time": 3
              }
            ],
            "left_time": 0,
            "other_time": 106
          }
        },
        "resource_wait_event_time": {
          "all_time": 146,
          "other_time": 0,
          "resource_wait_event_time_details": {
            "data_io_time": {
              "all_time": 0,
              "data_io_time_details": {
                "events": [
                  {
                    "event_name": "BufHashTableSearch",
                    "event_time": 2
                  }
                ],
                "left_time": 0,
                "other_time": 0
              }
            },
            "lock_time": {
              "all_time": 0,
              "lock_time_details": {
                "events": [],
                "left_time": 0,
                "other_time": 0
              }
            },
            "lwlock_time": {
              "all_time": 0,
              "lwlock_time_details": {
                "events": [],
                "left_time": 0,
                "other_time": 0
              }
            }
          }
        }
      }
    },
    "finish_time": "2025-01-10 01:05:20 +0000",
    "node_id": "95a5d1d7442345c9bc977f253d88a9f4no14",
    "schema_name": "\\\"$user\\\",public",
    "session_id": "139654820001344",
    "sql_exec_id": "1945836514002115145",
    "sql_id": "1252930335",
    "start_time": "2025-01-10 01:05:20 +0000",
    "trace_id": "",
    "transaction_id": "0",
    "user_name": "root"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
