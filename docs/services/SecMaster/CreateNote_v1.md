# CreateNote

创建评论

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/notes`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    **参数解释：**
    工作空间id。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --content
    required    string    body    评论的内容
  --type
    required    string    body    评论的类型
  --note_type
    optional    string    body    评论的动作类型
  --war_room_id
    optional    string    body    评论的对象ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster CreateNote/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreateNote/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "content": "评论测试",
    "note_type": "note",
    "type": "textMessage",
    "war_room_id": "123"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster CreateNote/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    **参数解释**:
    错误码
    **取值范围**:
    不涉及
  message
    string    **参数解释**:
    错误描述
    **取值范围**:
    不涉及
  success
    boolean    是否请求成功
  data.create_time
    string    创建时间
  data.update_time
    string    更新时间
  data.data.content
    string    评论的内容
  data.id
    string    评论唯一UUID
  data.is_deleted
    boolean    是否已删除
  data.marked_note
    boolean    标识是否是评论
  data.note_type
    string    评论的动作类型
  data.project_id
    string    项目ID
  data.type
    string    评论的类型
  data.user.id
    string    用户id
  data.user.name
    string    用户名称
  data.war_room_id
    string    评论的对象ID
  data.workspace_id
    string    空间
  data.content
    object    评论详情信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "data": {
    "content": {
      "come_from": "demo_user",
      "occurred_time": "2025-11-21T16:04:32.946Z+0800",
      "value": "\u003cp\u003enote test\u003c/p\u003e"
    },
    "create_time": "2025-11-20T15:41:37.959Z+0800",
    "data": {
      "content": "note test"
    },
    "id": "d235cdb7-3664-474b-9ab5-7f7a9356d5e3",
    "is_deleted": false,
    "marked_note": true,
    "note_type": "note",
    "project_id": "15645222e8744afa985c93dab6341da6",
    "type": "textMessage",
    "update_time": "2025-11-20T15:41:37.959Z+0800",
    "user": {
      "id": "demo_user",
      "name": "demo_user"
    },
    "war_room_id": "771b4a74-6f59-4b47-89ac-c8e4d6c13032",
    "workspace_id": "2b6b8a42-fd71-437f-8f3b-81160bf21418"
  },
  "message": "message",
  "success": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
