# ListIssueAssociatedCommits

查询当前工作项已经关联的代码提交记录 / 分支创建记录

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/issues/{{issue_id}}/associated-commits`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --issue_id
    required    integer    path    工作项ID
  --limit
    optional    integer    query    每页数量
  --offset
    optional    integer    query    偏移量
  --type
    optional    string    query    查询类型：commit（提交记录） || branch（分支记录）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ProjectMan ListIssueAssociatedCommits --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan ListIssueAssociatedCommits --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "issue_id": 1,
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
hcloud ProjectMan ListIssueAssociatedCommits --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  commits.[N].repository_id
    string    仓库ID
  commits.[N].branch_name
    string    分支名称
  commits.[N].commit_id
    string    commit id
  commits.[N].commit_short_id
    string    commit short id
  commits.[N].commit_msg
    string    commit 信息
  commits.[N].commit_url
    string    commit URL
  commits.[N].user.user_num_id
    integer    用户数字id
  commits.[N].user.user_id
    string    用户uuid
  commits.[N].user.user_name
    string    账号名
  commits.[N].user.nick_name
    string    用户昵称
  commits.[N].type
    string    查询的类型
  commits.[N].create_date
    string    创建时间
  commits.[N].update_date
    string    更新时间
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"commits\": [\n    {\n      \"repository_id\": \"1865706\",\n      \"branch_name\": \"master\",\n      \"commit_id\": \"f608b02311d90f311c41711fdf67003c31305b89\",\n      \"commit_short_id\": \"f608b023\",\n      \"commit_msg\": \"demo\",\n      \"commit_url\": \"https://xxx.xxx/xxxx/commit/791877f7d0e0b2032bc5e38425c1245e804e8741?ref=master\",\n      \"user\": {\n        \"user_num_id\": 4091,\n        \"user_id\": \"a360371833bf4c558f796fd707b44daf\",\n        \"user_name\": \"demo_user_name_xiongzhitest001\",\n        \"nick_name\": \"bear\"\n      },\n      \"type\": \"branch\",\n      \"create_date\": \"2021-11-18 19:47:34\",\n      \"update_date\": \"2021-11-18 19:47:34\"\n    }\n  ],\n  \"total\": \"success\"\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.00000001",
  "error_msg": "参数错误"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
