# ListIssueCommentsV4

获取工作项的评论

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/issues/{{issue_id}}/comments`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --issue_id
    required    integer    path    工作项id
  --limit
    optional    integer    query    每页显示的条数,最大显示100条
  --offset
    optional    integer    query    分页索引，偏移量
```

## 请求示例

```bash
hcloud ProjectMan ListIssueCommentsV4 --cli-profile=profileName --project_id=value --issue_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    评论总数
  comments.[N].comment
    string    评论内容
  comments.[N].id
    integer    评论id
  comments.[N].created_time
    string    评论时间
  comments.[N].timestamp
    string    评论时间戳
  comments.[N].user.user_num_id
    integer    发表评论用户id
  comments.[N].user.user_name
    string    发表评论用户名称
  comments.[N].user.nick_name
    string    发表评论用户昵称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"total\": 3,\n  \"comments\": [\n    {\n      \"comment\": \"\u003cp\u003e打的费\u003c/p\u003e\",\n      \"id\": 2777430,\n      \"created_time\": \"2019-10-18\",\n      \"timestamp\": \"1684220287000\",\n      \"user\": {\n        \"user_num_id\": 4091,\n        \"user_name\": \"demo_user_name\",\n        \"nick_name\": \"name\"\n      }\n    }\n  ]\n}"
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
