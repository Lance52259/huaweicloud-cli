# ShowIssueDetail

查询工作项详情

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v1/ipdprojectservice/projects/{{project_id}}/issues/{{issue_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --issue_id
    required    string    path    工作项唯一Id
  --issue_type
    required    string    query    工作项分类
  --domain_id
    optional    string    query    项目所属domainId
```

## 请求示例

```bash
hcloud ProjectMan ShowIssueDetail --cli-profile=profileName --project_id=value --issue_id=value --issue_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    状态
  message
    string    信息
  result.[N].{*}.id
    string    工作项ID
  result.[N].{*}.number
    string    工作项编号
  result.[N].{*}.title
    string    工作项标题
  result.[N].{*}.type
    string    工作项类型
  result.[N].{*}.stay_days
    integer    停留天数
  result.[N].{*}.tenant_id
    string    项目ID
  result.[N].{*}.created_date
    string    创建时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"status\": \"success\",\n  \"message\": null,\n  \"result\": [\n    {\n      \"id\": \"1135239465657217024\",\n      \"number\": \"BUG20250530487304\",\n      \"title\": \"Test_bug_关键问题\",\n      \"type\": \"bug\",\n      \"stay_days\": 1,\n      \"tenant_id\": \"4e919d73499648e3b0292cd3cbef806a\",\n      \"created_date\": \"1748591780337\"\n    }\n  ]\n}"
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
