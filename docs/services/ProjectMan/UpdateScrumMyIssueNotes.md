# UpdateScrumMyIssueNotes

更新工作项评论。

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v2/workitem/issue-note`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --id
    required    integer    body    **参数解释：**
    工作项id，可通过[高级查询工作项](ListIssuesV4.xml)接口获取，响应消息体中的**id**字段的值就是工作项id。
    **约束限制：**
    长度在1位到10位之间的纯数字。
    **取值范围：**
    最小长度：1，最大长度：10。
    **默认取值：**
    不涉及。
  --noteId
    required    integer    body    **参数解释：**
    工作项的评论id。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --notes
    required    string    body    **参数解释：**
    工作项的评论URL编码内容。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --projectUUId
    required    string    body    **参数解释**：
    项目的32位uuid，项目唯一标识。
    **约束限制**：
    由数字和英文组成的32字符串。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --type
    required    string    body    **参数解释**：
    工作项所属项目类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    scrum。
    **默认取值**：
    不涉及。
  --innerText
    optional    string    body    **参数解释：**
    工作项的评论内容。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud ProjectMan UpdateScrumMyIssueNotes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan UpdateScrumMyIssueNotes --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "id": 1,
    "innerText": "value",
    "noteId": 1,
    "notes": "value",
    "projectUUId": "value",
    "type": "value"
  }
}
```

```bash
hcloud ProjectMan UpdateScrumMyIssueNotes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.status
    string    **参数解释：**
    返回更新状态。
    **取值范围：**
    success：更新成功。
    error：更新失败。
  status
    string    **参数解释：**
    返回状态。
    **取值范围：**
    success：返回成功。
    error：返回失败。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "status": "success"
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
