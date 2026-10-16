# ShowIssueConfigFields

查询工作流字段配置信息

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v1/ipdprojectservice/projects/{{project_id}}/workflow-template/issue/fields`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --issue_category
    required    string    query    工作项类型
```

## 请求示例

```bash
hcloud ProjectMan ShowIssueConfigFields --cli-profile=profileName --project_id=value --issue_category=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    状态码
  message
    string    响应信息
  result.config_fields.[N].display_name
    string    查询结果
  result.config_fields.[N].show
    boolean    是否显示
  result.config_fields.[N].show_editable
    boolean    是否可编辑
  result.config_fields.[N].optional
    boolean    是否必填
  result.config_fields.[N].controlled
    boolean    是否受控
  result.config_fields.[N].issue_roles.[N]
    array<string>    可编辑的角色
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n\t\"status\": \"success\",\n\t\"message\": null,\n\t\"result\": {\n\t\t\"config_fields\": [\n\t\t\t{\n\t\t\t\t\"display_name\": \"退回结论\",\n\t\t\t\t\"show\": false,\n\t\t\t\t\"show_editable\": false,\n\t\t\t\t\"optional\": true,\n\t\t\t\t\"controlled\": false,\n\t\t\t\t\"issue_roles\": null\n\t\t\t}\n\t\t]\n\t}\n}"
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
