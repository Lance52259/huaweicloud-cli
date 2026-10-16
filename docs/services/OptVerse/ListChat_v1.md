# ListChat

获取对话列表。

- 云服务：OptVerse（OptVerse）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/chats`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --agent_type
    optional    string    query    **参数解释**：
    对话名称，支持模糊搜索。
    **约束限制**：
    不涉及
    **取值范围**：
    * optverse：天筹工具链
    * predict：预测工具链
    * demand：需求助手
    **默认取值**：
    不涉及
  --domain_type
    optional    string    query    **参数解释**：
    领域类型，仅agent_type为optverse时生效。
    **约束限制**：
    不涉及
    **取值范围**：
    * production-planning：生产计划
    * sequence-planning：生产排程
    * vrp：运输计划
    * optverse：通用数学规划
    **默认取值**：
    optverse
  --end_time
    optional    string    query    **参数解释**：
    筛选结束时间，按对话创建时间（create_time）过滤，包含边界。
    **约束限制**：
    不涉及
    **取值范围**：
    Unix时间戳（秒级），例如：1789991522。
    **默认取值**：
    不涉及
  --limit
    optional    integer    query    **参数解释**：
    限制量，单次查询总量。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[1,1000]。
    **默认取值**：
    100
  --offset
    optional    integer    query    **参数解释**：
    偏移量，查询起始偏移。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[0,100000000]。
    **默认取值**：
    0
  --sort_dir
    optional    string    query    **参数解释**：
    排序规则。
    **约束限制**：
    不涉及
    **取值范围**：
    - DESC：降序。
    - ASC：升序。
    **默认取值**：
    DESC
  --start_time
    optional    string    query    **参数解释**：
    筛选起始时间，按对话创建时间（create_time）过滤，包含边界。
    **约束限制**：
    不涉及
    **取值范围**：
    Unix时间戳（秒级），例如：1789991522。
    **默认取值**：
    不涉及
  --title
    optional    string    query    **参数解释**：
    对话名称，支持模糊搜索。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围为[1-500]个字符。
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud OptVerse ListChat/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OptVerse ListChat/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "agent_type": "value",
    "domain_type": "value",
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "start_time": "value",
    "title": "value"
  }
}
```

```bash
hcloud OptVerse ListChat/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  chats.[N].id
    string    **参数解释**：
    对话ID。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  chats.[N].title
    string    **参数解释**：
    对话名称。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  chats.[N].alias
    string    **参数解释**：
    对话别名。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  chats.[N].creator
    string    **参数解释**：
    对话创建者。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  chats.[N].create_time
    string    **参数解释**：
    创建对话时间。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  chats.[N].update_time
    string    **参数解释**：
    更新对话时间。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  chats.[N].top_time
    string    **参数解释**：
    置顶对话时间。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  count
    integer    **参数解释**：
    对话个数。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "chats": [
    {
      "alias": "demo_alias",
      "create_time": "2021-01-30T02:34:36Z",
      "creator": "test",
      "id": "56e0f1b0-ac10-46a5-8fa7-b26831d7d488",
      "title": "demo_title",
      "top_time": "2021-01-30T02:34:36Z",
      "update_time": "2021-01-30T02:34:36Z"
    }
  ],
  "count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
