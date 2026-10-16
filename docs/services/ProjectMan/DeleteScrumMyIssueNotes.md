# DeleteScrumMyIssueNotes

删除指定工作项下的评论。仅评论创建者可删除，删除评论后工作项的备注内容将被清空。
该接口会同步触发 testman 需求通知，用于跨系统数据同步。

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`DELETE /v2/workitem/issue-note`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --id
    required    integer    body    **参数解释**：
    评论ID。标识需要删除的工作项评论唯一记录。
    **约束限制**：
    评论必须存在，且当前用户必须是该评论的创建者。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --projectId
    required    string    body    **参数解释**：
    项目ID。标识当前评论所属的项目，用于权限校验与服务可用性校验。
    **约束限制**：
    32位UUID字符串，且必须与评论对应工作项所属项目保持一致。
    **取值范围**：
    32个字符，由小写字母和数字组成。
    **默认取值**：
    不涉及。
  --type
    optional    string    body    **参数解释**：
    工作项类型。标识当前操作对应的工作项类型分类。
    **约束限制**：
    不涉及。
    **取值范围**：
    - scrum：Scrum项目类型工作项
    - 其他类型取值请参考实际业务定义。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud ProjectMan DeleteScrumMyIssueNotes --cli-profile=profileName --id=1 --projectId=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.status
    string    **参数解释**：
    删除工作项评论的业务处理结果。
    **取值范围**：
    - success：删除工作项评论成功。
  status
    string    **参数解释**：
    接口整体响应状态。
    **取值范围**：
    - success：接口请求成功。
    - error：接口请求失败。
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
