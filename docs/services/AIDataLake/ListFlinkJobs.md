# ListFlinkJobs

查询工作空间下Flink作业列表。此接口为同步接口，响应中包含作业的概要信息，支持分页查询和多条件筛选。
可通过[查看Flink作业详情](ShowFlinkJob.xml)接口获取指定作业的完整信息。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/flink-jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --workspace_id
    required    string    path    **参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --create_time_after
    optional    integer    query    **参数解释**：用于查询创建时间在该时间点之后的作业。unix时间戳，单位：毫秒。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --create_time_before
    optional    integer    query    **参数解释**：用于查询创建时间在该时间点之前的作业。unix时间戳，单位：毫秒。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --create_user_id
    optional    string    query    **参数解释**：创建者用户ID（即IAM用户ID），用于按创建者筛选作业，获取方法请参见[获取账号ID](aidatalake_02_0030.xml)。
    **约束限制**：不涉及。
    **取值范围**：长度为1~256个字符，只能由英文字母和数字组成。
    **默认取值**：不涉及。
  --deployment_id
    optional    string    query    **参数解释**：已部署作业ID，用于按部署ID筛选作业。
    **约束限制**：不涉及。
    **取值范围**：长度为1~64个字符，只能由英文字母、数字、下划线和中划线组成。
    **默认取值**：不涉及。
  --endpoint_id
    optional    string    query    **参数解释**：作业运行的端点ID，用于按端点筛选作业。
    **约束限制**：不涉及。
    **取值范围**：采用UUID格式，固定36个字符。
    **默认取值**：不涉及。
  --endpoint_name
    optional    string    query    **参数解释**：通过端点名称检索的参数。
    **约束限制**：不涉及。
    **取值范围**：长度为1~64的中文、英文字母、数字、下划线、中划线、点号、空格的组合。
    **默认取值**：不涉及。
  --execution_mode
    optional    string    query    **参数解释**：执行模式，用于按执行模式筛选作业列表。
    **约束限制**：不涉及。
    **取值范围**：
      - STREAMING：流模式。
      - BATCH：批模式。
    **默认取值**：不涉及。
  --job_id
    optional    string    query    **参数解释**：Flink作业ID，用于按作业ID筛选，可通过[创建Flink作业](RunFlinkJob.xml)接口返回值获取。
    **约束限制**：不涉及。
    **取值范围**：采用UUIDv7格式，固定36个字符。
    **默认取值**：不涉及。
  --job_type
    optional    string    query    **参数解释**：作业类型，用于按作业类型筛选列表。
    **约束限制**：不涉及。
    **取值范围**：
      - FLINK_SQL_JOB：SQL作业。
      - FLINK_JAR_JOB：JAR作业。
      - FLINK_SQL_GATEWAY：SQL Gateway作业。
      - FLINK_PYTHON_JOB：Python作业。
    **默认取值**：不涉及。
  --labels
    optional    array    query    **参数解释**：标签过滤条件，用于按标签筛选作业。格式为key=value，支持多个标签。
    **约束限制**：最多10个标签。
  --limit
    optional    integer    query    **参数解释**：指定每一页返回的最大条目数。
    **约束限制**：不涉及。
    **取值范围**：1~100。
    **默认取值**：10。
  --marker
    optional    string    query    **参数解释**：上一页中最后一条记录id，查询第一页时传空值。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --name
    optional    string    query    **参数解释**：作业名称，用于按作业名称模糊筛选。
    **约束限制**：不涉及。
    **取值范围**：长度为1~128个字符，以字母或数字开头和结尾，中间可包含字母、数字、下划线和中划线。
    **默认取值**：不涉及。
  --page_reverse
    optional    boolean    query    **参数解释**：分页查询方向，用于控制翻页方向。
    **约束限制**：与marker参数配合使用。当page_reverse=true时，必须传入marker参数，否则返回400错误。
    **取值范围**：
      - true：向前翻页（查询marker之前的数据）。
      - false：向后翻页（查询marker之后的数据）。
    **默认取值**：false。
  --state
    optional    array    query    **参数解释**：Flink作业状态，用于按状态筛选作业列表。数组元素为FlinkJobState枚举，取值如下：
      - CREATED：已创建。
      - STARTING：启动中。
      - RUNNING：运行中。
      - CANCELLING：停止中。
      - FAILED：已失败。
      - CANCELLED：已停止。
      - FINISHED：已完成。
    **约束限制**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake ListFlinkJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake ListFlinkJobs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "workspace_id": "value"
  },
  "query": {
    "create_time_after": 1,
    "create_time_before": 1,
    "create_user_id": "value",
    "deployment_id": "value",
    "endpoint_id": "value",
    "endpoint_name": "value",
    "execution_mode": "value",
    "job_id": "value",
    "job_type": "value",
    "labels": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name": "value",
    "page_reverse": true,
    "state": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake ListFlinkJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  page_info
    string    **参数解释**：分页游标信息。
  page_info.next_marker
    string    **参数解释**：下一页查询marker值，若为空表示当前已是最后一页。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  page_info.previous_marker
    string    **参数解释**：返回前一页查询地址，为空则表示是第一页。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  page_info.current_count
    integer    **参数解释**：本次查询记录总数。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  jobs.[N].job_id
    string    **参数解释**：Flink作业ID。
    **取值范围**：UUIDv7格式，固定36位，由英文小写字母、数字及中划线组成。
  jobs.[N].name
    string    **参数解释**：作业名称。
    **取值范围**：1~128个字符，以字母或数字开头和结尾，中间可包含字母、数字、下划线和中划线。
  jobs.[N].endpoint_id
    string    **参数解释**：作业运行的端点ID。
    **取值范围**：采用UUID格式，固定36个字符。
  jobs.[N].endpoint_name
    string    **参数解释**：作业运行的端点名称。
    **取值范围**：只能由英文小写字母、数字及中划线组成，以英文小写字母开头，以英文小写字母或数字结尾，且长度为1~63个字符。
  jobs.[N].job_type
    string    **参数解释**：作业类型。
    **取值范围**：
      - FLINK_JAR_JOB：JAR作业。
      - FLINK_SQL_JOB：SQL作业。
      - FLINK_SQL_GATEWAY：SQL Gateway作业。
      - FLINK_PYTHON_JOB：Python作业。
  jobs.[N].status
    string    **参数解释**：作业状态信息，包含状态值和状态消息。
  jobs.[N].status.state
    string    **参数解释**：作业当前状态。
    **取值范围**：
      - CREATED：已创建。
      - STARTING：启动中。
      - RUNNING：运行中。
      - CANCELLING：停止中。
      - FAILED：已失败。
      - CANCELLED：已停止。
      - FINISHED：已完成。
  jobs.[N].status.state
    string    **参数解释**：作业状态的枚举字段。
    **约束限制**：不涉及。
    **取值范围**：
      - CREATED：已创建。
      - STARTING：启动中。
      - RUNNING：运行中。
      - CANCELLING：停止中。
      - FAILED：已失败。
      - CANCELLED：已停止。
      - FINISHED：已完成。
    **默认取值**：不涉及。
  jobs.[N].status.state_message
    string    **参数解释**：状态消息详情，包含状态变更的补充说明或错误信息。
    **取值范围**：0~1024个字符。
  jobs.[N].execution_mode
    string    **参数解释**：执行模式，用于指定Flink作业的执行模式。
    **取值范围**：
      - STREAMING：流模式。
      - BATCH：批模式。
  jobs.[N].execution_mode
    string    **参数解释**：执行模式枚举。
    **约束限制**：不涉及。
    **取值范围**：
      - STREAMING：流模式。
      - BATCH：批模式。
    **默认取值**：不涉及。
  jobs.[N].metric
    string    **参数解释**：作业指标信息，包含CPU、内存、磁盘使用量。
  jobs.[N].metric.total_memory
    integer    **参数解释**：总内存，单位MB。
    **取值范围**：0~9223372036854775807。
  jobs.[N].metric.total_cpu
    integer    **参数解释**：总CPU，单位毫核。
    **取值范围**：0~9223372036854775807。
  jobs.[N].metric.total_disk
    integer    **参数解释**：总磁盘容量，单位GB。
    **取值范围**：0~9223372036854775807。
  jobs.[N].create_time
    integer    **参数解释**：创建时间戳。
    **取值范围**：0~4102416000000，13位毫秒时间戳。
  jobs.[N].create_user
    string    **参数解释**：创建者信息。
  jobs.[N].create_user.user_id
    string    **参数解释**：创建者用户ID，用于标识作业的创建者。
    **取值范围**：长度为1~128个字符，只能由英文字母和数字组成。
  jobs.[N].create_user.user_name
    string    **参数解释**：创建者用户名称，用于显示作业的创建者名称。
    **取值范围**：长度为0~128个字符。
  jobs.[N].update_time
    integer    **参数解释**：更新时间戳。
    **取值范围**：0~4102416000000，13位毫秒时间戳。
  jobs.[N].update_user
    string    **参数解释**：更新者信息。
  jobs.[N].update_user.user_id
    string    **参数解释**：更新者用户ID，用于标识作业的更新者。
    **取值范围**：长度为1~128个字符，只能由英文字母和数字组成。
  jobs.[N].update_user.user_name
    string    **参数解释**：更新者用户名称，用于显示作业的更新者名称。
    **取值范围**：长度为0~128个字符。
  jobs.[N].log_url
    string    **参数解释**：日志归档路径OBS URL，用于查看作业执行日志。
    **取值范围**：OBS URL格式，长度为1~1024个字符。
  jobs.[N].description
    string    **参数解释**：作业描述信息。
    **取值范围**：1~512个字符。
  jobs.[N].alert_enabled
    boolean    **参数解释**：该作业是否开启失败告警通知。
    **取值范围**：
      - true：开启。作业运行失败或提交失败时会向客户发送告警通知。
      - false：关闭。作业失败时不发送告警通知。
    **默认取值**：false，不指定时默认关闭。
  jobs.[N].start_time
    integer    **参数解释**：作业开始运行的时间戳（进入RUNNING状态的时间）。
    **取值范围**：0 ~ 4102416000000，13位毫秒时间戳。
  jobs.[N].end_time
    integer    **参数解释**：作业结束时间戳（进入终态 FINISHED/CANCELLED/FAILED的时间）。
    **取值范围**：0 ~ 4102416000000，13位毫秒时间戳。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "create_time": 1705896000000,
      "create_user": {
        "user_id": "user001",
        "user_name": "testuser"
      },
      "description": "测试Flink作业。",
      "endpoint_id": "4702a179-xxxx-xxxx-81c3-6cd4d8090671",
      "execution_mode": "STREAMING",
      "job_id": "019f609a-e90c-xxxx-xxxx-a4ec9018e7f2",
      "log_url": "obs://my-flink-bucket/aidatalake/workspace_57fd5733-xxxx-xxxx-85a9-c6e7f39b1891/flink/endpoint_4702a179-xxxx-xxxx-81c3-6cd4d8090671/jobs/logs/019f609a-e90c-xxxx-xxxx-a4ec9018e7f2",
      "metric": {
        "total_cpu": 2000,
        "total_disk": 30,
        "total_memory": 4096
      },
      "name": "test-flink-job",
      "status": {
        "state": "RUNNING",
        "state_message": ""
      },
      "update_time": 1705896000000,
      "update_user": {
        "user_id": "user001",
        "user_name": "testuser"
      }
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": null,
    "previous_marker": null
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIDataLake.01011001",
  "error_msg": "Invalid parameter",
  "solution_msg": "Please check the input parameters according to the documentation."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AIDataLake.01011003",
  "error_msg": "auth token not exists in header",
  "solution_msg": "Please check if auth token is included in the request header."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AIDataLake.01011005",
  "error_msg": "current account has no permission",
  "solution_msg": "Please connect administrators to add permission."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AIDataLake.01010001",
  "error_msg": "Internal system error",
  "solution_msg": "Contact operations for analysis."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
