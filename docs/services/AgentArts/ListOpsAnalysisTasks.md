# ListOpsAnalysisTasks

本接口用于查询当前租户下的分析任务列表，支持通过任务名称、任务状态进行过滤，并支持分页功能。同时，响应中会返回全局状态的分组统计信息。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/analysis-tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    **参数解释：**
    限制数量。
    **约束限制：**
    不涉及。
    **取值范围：**
    正整数，最大值100。
    **默认取值：**
    100。
  --name
    optional    string    query    **参数解释：**
    任务名称，用于根据名称关键词筛选任务。
    
    **约束限制：**
    支持包含匹配的模糊搜索。
    
    **取值范围：**
    长度0-64个字符。
    
    **默认取值：**
    无
  --offset
    optional    integer    query    **参数解释：**
    返回结果偏移量。
    **约束限制：**
    必须为非负整数。
    **取值范围：**
    0-100000。
    **默认取值：**
    0。
  --status
    optional    string    query    **参数解释：**
    任务状态，用于根据状态筛选任务。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    draft：草稿态，scheduled：待运行，running：运行中，paused：已暂停，completed：已完成，fail：失败，stopping：停止中，stopped：已停止。
    
    **默认取值：**
    无
  --tag_key_exists
    optional    array    query    **参数解释**： 
    需要匹配的包含该标签名称的资源。
    **约束限制**:
    支持批量查询多个标签名，最多支持10个标签。
    **取值范围**：
    最小数量 0，最大数量 10
    **默认取值**:
    不涉及。
  --tag_key_matches
    optional    array    query    **参数解释**： 
    需要匹配的包含该标签的资源，需要和tag_value_matches条件配合使用，tag_key_matches和tag_value_matches的元素个数需要一致，且标签顺序需要完全匹配，不支持空字符串。
    **约束限制**:
    支持批量查询多个标签，最多支持10个标签。tag_key_matches和tag_value_matches键值对不可重复.
    **取值范围**：
    最小数量0，最大数量 10
    **默认取值**:
    不涉及。
  --tag_match_policy
    optional    string    query    **参数解释**:
    标签匹配模式，仅针对tag_key_exists，tag_key_matches，tag_value_matches参数生效。
    - ALL: 若请求中包含tag_key_exists参数，查询规则为资源标签需要包含tag_key_exists中的所有元素，若请求中tag_key_matches以及tag_value_matches参数存在，查询规则为资源标签需要包含所有tag_key_matches以及tag_value_matches参数中指定的key-value对应的标签。
    三个参数都存在时，取tag_key_exists和tag_key_matches，tag_value_matches的交集 
    - ANY: 若请求中包含tag_key_exists参数，查询规则为资源标签需要包含tag_key_exists中的任意一个元素，若请求中tag_key_matches以及tag_value_matches参数存在，查询规则为资源标签需要包含tag_key_matches以及tag_value_matches参数中任意一个key-value对应的标签。
    三个参数都存在时，取tag_key_exists和tag_key_matches，tag_value_matches的并集
    **约束限制**:
    不涉及。
    **取值范围**：
    长度为1-3个字符。允许的值为：
    - ALL
    - ANY
    **默认取值**:
    ALL
  --tag_value_matches
    optional    array    query    **参数解释**： 
    需要匹配的包含该标签的资源，需要和tag_key_matches条件配合使用，tag_key_matches和tag_value_matches的元素个数需要一致，且标签顺序需要完全匹配，支持空字符串。
    **约束限制**:
    支持批量查询多个标签，最多支持10个标签。tag_key_matches和tag_value_matches键值对不可重复.
    **取值范围**：
    最小数量 0，最大数量 10
    **默认取值**:
    不涉及。
```

## 请求示例

1. 执行 `hcloud AgentArts ListOpsAnalysisTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ListOpsAnalysisTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "status": "value",
    "tag_key_exists": [
      "value1"
    ],
    "tag_key_matches": [
      "value1"
    ],
    "tag_match_policy": "value",
    "tag_value_matches": [
      "value1"
    ]
  }
}
```

```bash
hcloud AgentArts ListOpsAnalysisTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释：**
    满足过滤条件的记录总数，用于计算分页总页数。
    
    **取值范围：**
    0-100的整数。
  status_count.draft
    integer    **参数解释：**
    草稿任务个数。
    
    **取值范围：**
    0-1000的整数。
  status_count.scheduled
    integer    **参数解释：**
    待运行的任务个数。
    
    **取值范围：**
    0-1000的整数。
  status_count.running
    integer    **参数解释：**
    运行中任务个数。
    
    **取值范围：**
    0-1000的整数。
  status_count.paused
    integer    **参数解释：**
    已暂停任务个数。
    
    **取值范围：**
    0-1000的整数。
  status_count.completed
    integer    **参数解释：**
    完成的任务个数。
    
    **取值范围：**
    0-1000的整数。
  status_count.fail
    integer    **参数解释：**
    失败任务个数。
    
    **取值范围：**
    0-1000的整数。
  status_count.stopping
    integer    **参数解释：**
    停止中任务个数。
    
    **取值范围：**
    0-1000的整数。
  status_count.stopped
    integer    **参数解释：**
    已停止任务个数。
    
    **取值范围：**
    0-1000的整数。
  tasks.[N].id
    string    **参数解释：**
    智能体优化任务ID。
    
    **取值范围：**
    UUID格式字符串。
  tasks.[N].name
    string    **参数解释：**
    任务名称，用于标识和区分不同的分析任务。
    
    **取值范围：**
    长度1-64个字符，支持中文、字母、数字、中划线及下划线。
  tasks.[N].description
    string    **参数解释：**
    任务的详细描述，用于记录任务目的或备注信息。
    
    **取值范围：**
    长度0-1024个字符。
  tasks.[N].agent.type
    string    **参数解释：**
    智能体类型。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    agent：单智能体，workflow：工作流，agentrun：部署在运行时的智能体，third_party：三方接入观测的智能体。
    
    **默认取值：**
    无
  tasks.[N].agent.id
    string    **参数解释：**
    智能体ID，对应AgentArts平台中的智能体实例。
    可在AgentArts平台“智能体管理”页面获取ID，注意对应的智能体需要是“已提交”状态。
    
    **约束限制：**
    必须是系统中存在的真实ID。
    
    **取值范围：**
    有效标识符字符串。
    
    **默认取值：**
    无
  tasks.[N].agency_name
    string    **参数解释：**
    委托名称，赋予服务访问用户资源的权限。
    
    **取值范围：**
    合法的委托名称字符串。
  tasks.[N].status
    string    **参数解释：**
    任务状态。
    
    **取值范围：**
    draft：草稿态，scheduled：待运行，running：运行中，paused：已暂停，completed：已完成，fail：失败，stopping：停止中，stopped：已停止。
  tasks.[N].created_at
    integer    **参数解释：**
    创建时间，单位：毫秒（13位时间戳）。
    
    **取值范围：**
    13位毫秒级时间戳。
  tasks.[N].updated_at
    integer    **参数解释：**
    更新时间（单位：毫秒）
    
    **取值范围：**
    13位毫秒级时间戳。
  tasks.[N].next_fire_time
    integer    **参数解释：**
    计划下次执行时间。对于待运行、运行中的周期任务，显示下一个task instance时间。对于其他状态的周期任务为null。对待运行的单次任务显示计划运行时间。无后续调度时为 null。
    
    **取值范围：**
    13位毫秒级时间戳或 null。
  tasks.[N].tags.[N].key
    string    **参数解释：**
    标签键，标识资源的分类维度。
    
    **约束限制：**
    不能为空或者空字符串，不能为空格，校验和使用之前先trim前后半角空格。最大长度128个unicode字符。
    
    **取值范围：**
    最大长度128个unicode字符。
    
    **默认取值：**
    无
  tasks.[N].tags.[N].value
    string    **参数解释：**
    标签值，具体的分类值。
    
    **约束限制：**
    不校验字符集范围。
    
    **取值范围：**
    不校验字符集范围。每个值最大长度255个unicode字符。
    
    **默认取值：**
    无
  tasks.[N].progress.total
    integer    **参数解释：** 
    对于周期任务，表示总计计划执行的次数。
    对于运行中的单次任务，值为计划要分析的trace条数。
    对还未开始运行的单次任务，值为null。
    **取值范围：** null或0-5000
  tasks.[N].progress.progressed
    integer    **参数解释：** 
    对于周期任务，表示已经处理的次数。
    对于运行中的单次任务，值为计划要已分析的trace条数。
    对还未开始运行的单次任务，值为0。
    **取值范围：** 0-5000
  tasks.[N].progress.progress_rate
    integer    **参数解释：** 
    进度百分比
    **取值范围：** 
    0-100
  tasks.[N].execution_strategy.start_time
    integer    **参数解释：**
    开始时间（单位：毫秒数）
    
    **约束限制：**
    不超过当前时间的前31天。
    
    **取值范围：**
    13位毫秒级时间戳。
    
    **默认取值：**
    无。
  tasks.[N].execution_strategy.end_time
    integer    **参数解释：**
    结束时间（单位：毫秒数）
    
    **约束限制：**
    无。
    
    **取值范围：**
    13位毫秒级时间戳。
    
    **默认取值：**
    无。
  tasks.[N].execution_strategy.repeat
    boolean    **参数解释：**
    是否重复执行。
    
    **约束限制：**
    无。
    
    **取值范围：**
    ture或者false。
    
    **默认取值：**
    false。
  tasks.[N].execution_strategy.repeat_type
    string    **参数解释：**
    重复周期类型。
    
    **约束限制：**
    无。
    
    **取值范围：**
    daily：天重复，weekly：周重复。
    
    **默认取值：**
    无。
  tasks.[N].execution_strategy.repeat_interval
    integer    **参数解释：**
    重复周期。
    
    **约束限制：**
    无。
    
    **取值范围：**
    1到6之间的数字。
    
    **默认取值：**
    无。
  tasks.[N].execution_strategy.day_of_week
    integer    **参数解释：**
    周重复时，每周几执行。
    
    **约束限制：**
    仅 repeat_type=weekly 时必填且非 null；repeat_type=daily 时必须为 null（或不上送）。无语义即 null。
    
    **取值范围：**
    1到7之间的数字，分别代表周一到周日；daily 场景为 null。
    
    **默认取值：**
    无。
  tasks.[N].status_count.scheduled
    integer    **参数解释：** 待运行task_instance个数。 **取值范围：** 0-30的整数。
  tasks.[N].status_count.running
    integer    **参数解释：** 运行中task_instance个数。 **取值范围：** 0-30的整数。
  tasks.[N].status_count.skipped
    integer    **参数解释：** 跳过task_instance个数。 **取值范围：** 0-30的整数。
  tasks.[N].status_count.success
    integer    **参数解释：** 成功完成task_instance个数。 **取值范围：** 0-30的整数。
  tasks.[N].status_count.fail
    integer    **参数解释：** 运行失败task_instance个数。 **取值范围：** 0-30的整数。
  tasks.[N].status_count.stopped
    integer    **参数解释：** 已停止task_instance个数。 **取值范围：** 0-30的整数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "status_count": {
    "completed": 0,
    "draft": 1,
    "fail": 0,
    "paused": 0,
    "running": 1,
    "scheduled": 0,
    "stopped": 0,
    "stopping": 0
  },
  "tasks": [
    {
      "agency_name": "ops-analysis-trust",
      "agent": {
        "id": "f0fab58d-8285-4c47-b856-1079cad579da",
        "type": "agent"
      },
      "created_at": 1744214400000,
      "description": "每日分析任务",
      "execution_strategy": {
        "end_time": 1744819200000,
        "repeat": true,
        "repeat_interval": 1,
        "repeat_type": "daily",
        "start_time": 1744214400000
      },
      "id": "57ae91cf2f504899921a50d1c75f0547",
      "name": "daily-analysis",
      "next_fire_time": 1744300800000,
      "progress": {
        "progress_rate": 28,
        "progressed": 2,
        "total": 7
      },
      "status": "running",
      "tags": [],
      "updated_at": 1744218000000
    },
    {
      "agency_name": "ops-analysis-trust",
      "agent": {
        "id": "4fced79e-02bd-4a1f-addb-1980445a7523",
        "type": "workflow"
      },
      "created_at": 1744214400000,
      "description": "草稿态任务",
      "execution_strategy": {
        "end_time": 1744387200000,
        "repeat": false,
        "start_time": 1744300800000
      },
      "id": "a1b2c3d4e5f6470080a1b2c3d4e5f647",
      "name": "draft-task",
      "next_fire_time": null,
      "progress": {
        "progress_rate": 0,
        "progressed": 0,
        "total": null
      },
      "status": "draft",
      "tags": [],
      "updated_at": 1744214400000
    }
  ],
  "total": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.07000101",
  "error_msg": "优化任务已存在"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "AgentArts.07000101",
      "error_msg": "模型优化任务已存在"
    }
  ],
  "encoded_authorization_message": "encoded_authorization_message",
  "error_code": "AgentArts.07000403",
  "error_msg": "权限不足，拒绝访问"
}
```
### 错误响应示例（HTTP 429）

```json
{
  "error_code": "AgentArts.07000101",
  "error_msg": "优化任务已存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.07000101",
  "error_msg": "优化任务已存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
