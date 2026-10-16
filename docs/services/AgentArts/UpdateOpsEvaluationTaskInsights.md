# UpdateOpsEvaluationTaskInsights

该接口用于更新用户对于洞察内容的反馈。
适用场景：用户反馈建议。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`PUT /v1/ops/evaluation-tasks/{{task_id}}/insights`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    **参数解释：**
    评估任务的唯一标识符（ID）。该参数嵌入在API路径中，用于定位需要操作的具体任务实例。
    **约束限制：**
    长度为0到100个字符的字符串。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --check_option.[N]
    optional    array<string>    body    用户选定的选项的变量名。
  --other_content
    optional    string    body    用户反馈内容
  --status
    optional    string    body    点赞点踩状态，GOOD点赞，BAD点踩，NONE表示无反馈。
```

## 请求示例

1. 执行 `hcloud AgentArts UpdateOpsEvaluationTaskInsights --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts UpdateOpsEvaluationTaskInsights --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "check_option": [
      {}
    ],
    "other_content": "value",
    "status": "value"
  },
  "path": {
    "task_id": "value"
  }
}
```

```bash
hcloud AgentArts UpdateOpsEvaluationTaskInsights --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    执行成功无错误时返回该内容，通常设置为空即可。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": ""
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.03400003",
  "error_msg": "评估对象不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.03500001",
  "error_msg": "查询过程出错"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
