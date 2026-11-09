# ListNotes

搜索评论列表

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/notes/search`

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
  --from_date
    optional    string    body    搜索起始时间
  --limit
    optional    integer    body    分页查询参数，用于指定一次查询最多的结果数，从1开始。
  --offset
    optional    integer    body    分页查询参数。用于指定查询结果的起始位置，从0开始。
  --order
    optional    string    body    升序/降序
  --sort_by
    optional    string    body    排序字段
  --to_date
    optional    string    body    搜索结束时间
  --war_room_id
    optional    string    body    评论的对象ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster ListNotes/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListNotes/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "from_date": "2022-04-11T03:19:11Z+0800",
    "limit": 10,
    "offset": 0,
    "order": "DESC",
    "sort_by": "create_time",
    "to_date": "2022-04-11T03:19:11Z+0800",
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
hcloud SecMaster ListNotes/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
  total
    integer    总条数
  size
    integer    分页查询数据大小
  page
    integer    当前页码
  success
    boolean    是否请求成功
  data.[N].create_time
    string    创建时间
  data.[N].update_time
    string    更新时间
  data.[N].data.content
    string    评论的内容
  data.[N].id
    string    评论唯一UUID
  data.[N].is_deleted
    boolean    是否已删除
  data.[N].marked_note
    boolean    标识是否是评论
  data.[N].note_type
    string    评论的动作类型
  data.[N].project_id
    string    项目ID
  data.[N].type
    string    评论的类型
  data.[N].user.id
    string    用户id
  data.[N].user.name
    string    用户名称
  data.[N].war_room_id
    string    评论的对象ID
  data.[N].workspace_id
    string    空间
  data.[N].content
    object    评论详情信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "data": [
    {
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
    }
  ],
  "message": "message",
  "page": 0,
  "size": 5,
  "success": true,
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
