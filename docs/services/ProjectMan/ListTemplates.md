# ListTemplates

查询项目模板

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --tracker_id
    optional    string    query    工作项类型id
```

## 请求示例

```bash
hcloud ProjectMan ListTemplates --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  templates.[N].id
    integer    模板id
  templates.[N].project_id
    integer    项目id
  templates.[N].tracker_id
    integer    工作项类型id
  templates.[N].description
    string    工作项详情模板描述内容
  templates.[N].issue_field_config
    string    模板配置
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"templates\": [\n      {\n          \"id\": 1793674,\n          \"project_id\": 30384422,\n          \"tracker_id\": 2,\n          \"description\": \"\",\n          \"issue_field_config\": \"\"\n      }\n  ]\n}"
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
