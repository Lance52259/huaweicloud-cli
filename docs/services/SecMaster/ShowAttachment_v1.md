# ShowAttachment

获取附件详情信息

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/attachment/{{attach_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --attach_id
    required    string    path    附件ID
  --workspace_id
    required    string    path    **参数解释**:
    工作空间ID
    **取值范围**:
    不涉及
```

## 请求示例

```bash
hcloud SecMaster ShowAttachment/v1 --cli-profile=profileName --project_id=value --attach_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  message
    string    错误信息
  success
    boolean    请求状态
  request_id
    string    请求id
  data.id
    string    附件id
  data.file_name
    string    附件名称
  data.file_folder
    string    文件夹.
  data.workspace_id
    string    当前的工作空间id
  data.creator_id
    string    创建者ID
  data.creator_name
    string    创建者名称
  data.create_time
    string    创建时间
  data.update_time
    string    更新时间
  data.modifier_id
    string    修改者ID
  data.modifier_name
    string    修改者名称
  data.is_deleted
    string    是否删除.
  data.storage_type
    string    存储类型.
  data.storage_url
    string    存储url.
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "data": {
    "create_time": "2024-06-19T19:29:02.000Z+0800",
    "creator_id": "r00000001",
    "creator_name": "r00000001",
    "file_folder": "component/1a9e0d32-8b2b-43cb-9d30-8eefda1c8021/",
    "file_name": "test.doc",
    "id": "5d4157f4-4811-430c-9d69-25f3137cbc80",
    "is_deleted": "true",
    "modifier_id": "r00000001",
    "modifier_name": "r00000001",
    "storage_type": "obs",
    "storage_url": "obs",
    "update_time": "2024-06-19T19:29:02.000Z+0800",
    "workspace_id": "909494e3-558e-46b6-a9eb-07a8e18ca624"
  },
  "message": "message",
  "request_id": "xxxxxx",
  "success": true
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
