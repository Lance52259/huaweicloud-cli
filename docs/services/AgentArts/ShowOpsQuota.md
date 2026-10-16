# ShowOpsQuota

该接口用于获取当前项目的配额信息，支持查询各类任务的数量上限和剩余配额，适用于资源管理和容量规划的场景。
适用场景：
- 任务创建前查询当前项目的资源限制和剩余容量，避免因配额不足导致任务创建失败。
- 查看各类任务的已用配额和总量，掌握项目的资源消耗状况。
- 当配额接近上限时，通过查询结果进行容量规划和预警。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/quotas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_type
    optional    string    query    **参数解释：**
    任务的类型分类标识。该参数用于在查询列表时进行过滤，以便区分并获取特定类别的任务（例如：评估任务、数据合成任务等）。
    **约束限制：**
    字符串长度为0-1,200。
    **取值范围：**
    0-1200字符。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud AgentArts ShowOpsQuota --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.[N].task_type
    string    **参数解释：**
    任务的类型分类。
    **约束限制：**
    长度为0到10000个字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  quotas.[N].total_task_count
    integer    **参数解释：**
    当前已消耗的任务总数。
    **约束限制：**
    0到int64 最大值。
    **取值范围：**
    0到9223372036854775807。
    **默认取值：**
    0。
  quotas.[N].free_task_quota_limit
    integer    **参数解释：**
    免费任务的配额上限。
    **约束限制：**
    0到int64 最大值。
    **取值范围：**
    0到9223372036854775807。
    **默认取值：**
    0。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": [
    {
      "free_task_quota_limit": 10,
      "task_type": "evaluation",
      "total_task_count": 10
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.03400001",
  "error_msg": "请求错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
