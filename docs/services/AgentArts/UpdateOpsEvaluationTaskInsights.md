# UpdateOpsEvaluationTaskInsights

该接口用于更新用户对于洞察内容的反馈。
适用场景：用户反馈建议。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`PUT /v1/ops/evaluation-tasks/{{task_id}}/insights`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud AgentArts UpdateOpsEvaluationTaskInsights --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts UpdateOpsEvaluationTaskInsights --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "check_option": [
      {}
    ],
    "other_content": "string",
    "status": "GOOD/BAD/NONE"
  },
  "path": {
    "task_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AgentArts UpdateOpsEvaluationTaskInsights --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
