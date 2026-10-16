# ListItemCommits

工作项关联的提交信息

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/items/{{item_id}}/commits`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud CodeArtsRepo ListItemCommits/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListItemCommits/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud CodeArtsRepo ListItemCommits/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
