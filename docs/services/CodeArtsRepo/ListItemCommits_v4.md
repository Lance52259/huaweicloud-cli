# ListItemCommits

工作项关联的提交信息

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/items/{{item_id}}/commits`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --item_id
    required    string    path    **参数解释：**
    工作项Id。
    **约束限制：**
    不涉及
     **取值范围：**
    字符串长度不少于1，不超过128。
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
  --type
    optional    string    query    **参数解释：**
    工作项关联的提交类型。
    **约束限制：**
    不涉及
     **取值范围：**
    - commit，提交。
    - branch，分支。
    - mergerequest，合并请求。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ListItemCommits/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListItemCommits/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "item_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ListItemCommits/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    integer    **参数解释：**
    关联Id。
    **取值范围：**
    不涉及
  [N].title
    string    **参数解释：**
    合并请求标题。
    **取值范围：**
    不涉及。
  [N].result
    integer    **参数解释：**
    仓库状态。
    **取值范围：**
    - 1，关联成功。
    - 2，关联失败。
    - 3，流转成功。
  [N].type
    string    **参数解释：**
    关联提交类型。
    **取值范围：**
    - commit，提交。
    - branch，分支。
    - mergerequest，合并请求。
  [N].message
    string    **参数解释：**
    关联失败的失败原因。
    **取值范围：**
    不涉及。
  [N].item_id
    string    **参数解释：**
    工作项Id。
    **取值范围：**
    不涉及。
  [N].repository_id
    string    **参数解释：**
    仓库Id。
    **取值范围：**
    不涉及。
  [N].branch_name
    string    **参数解释：**
    分支名。
    **取值范围：**
    不涉及。
  [N].user_name
    string    **参数解释：**
    用户名。
    **取值范围：**
    不涉及。
  [N].commit_id
    string    **参数解释：**
    提交Id。
    **取值范围：**
    不涉及。
  [N].commit_short_id
    string    **参数解释：**
    提交短Id。
    **取值范围：**
    不涉及。
  [N].commit_msg
    string    **参数解释：**
    提交信息。
    **取值范围：**
    不涉及。
  [N].commit_url
    string    **参数解释：**
    提交访问地址。
    **取值范围：**
    不涉及。
  [N].iam_id
    string    **参数解释：**
    iamId。
    **取值范围：**
    不涉及。
  [N].create_at
    string    **参数解释：**
    创建时间。
    **取值范围：**
    不涉及。
  [N].update_at
    string    **参数解释：**
    更新时间。
    **取值范围：**
    不涉及。
  [N].item_url
    string    **参数解释：**
    工作项访问地址。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "branch_name": "dev1",
    "commit_id": "9052a9accb4b2838daefeda790bda8c871ee3551",
    "commit_msg": "更新 README.md fix #9261401 dev123",
    "commit_short_id": "9052a9ac",
    "commit_url": "https://example.com/codehub/2111984490/9052a9accb4b2838daefeda790bda8c871ee3551/commitdetail",
    "create_at": "2025-09-17T07:58:59Z",
    "iam_id": "c369c68f1ff84679b5a8ed904d8bff1c",
    "id": 2111625445,
    "item_id": "9261401",
    "item_url": "https://example.com/projectman/scrum/936c6b54d29446958a7e668d04eceaac/task/detail/9261401",
    "message": null,
    "repository_id": "2111984490",
    "result": 3,
    "title": null,
    "type": "commit",
    "update_at": "null,",
    "user_name": "CodeHub_beta_dev"
  }
]
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "DEV-23-50723",
  "error_msg": "查询问题单没权限"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
