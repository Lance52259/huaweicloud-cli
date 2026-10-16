# DeleteApprovalAttachment

删除指定的附件

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`DELETE /rest/approval/v3.0/attachment/{{attachment_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --attachment_id
    required    string    path    待删除附件的id，参数最大长度36。
  --step_id
    optional    string    query    附件对象所属的审批任务的步骤id，参数最大长度64。
  --task_id
    optional    string    query    附件对象所属的审批任务id，参数最大长度64。
```

## 请求示例

```bash
hcloud ManageOneSCHCS DeleteApprovalAttachment --cli-profile=profileName --attachment_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
