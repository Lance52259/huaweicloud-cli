# ShowProjectInfoV4

获取项目详情

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud ProjectMan ShowProjectInfoV4 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  project.project_num_id
    integer    项目numId
  project.project_id
    string    项目uuid
  project.name
    string    项目名称
  project.created_on
    integer    项目创建时间
  project.updated_on
    integer    项目更新时间
  project.project_type
    string    项目类型
  project.archive
    integer    是否归档
  project.enterprise_id
    string    企业项目id
  project.project_code
    string    项目代号
  project.creator.user_num_id
    integer    创建人num_id
  project.creator.user_id
    string    创建人uuid
  project.creator.user_name
    string    创建人姓名
  project.creator.domain_id
    string    创建人租户id
  project.creator.domain_name
    string    创建人租户名称
  project.creator.nick_name
    string    创建人昵称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"project\": {\n    \"project_num_id\": 3183801,\n    \"project_id\": \"41bd3eab86544863b8fc92ffcd35e3c8\",\n    \"name\": \"aaa\",\n    \"created_on\": 1576114296000,\n    \"updated_on\": 1576114296000,\n    \"project_type\": \"scrum\",\n    \"archive\": 1,\n    \"enterprise_id\": \"041bd3eab86544863b8f92ffcd35e218\",\n    \"project_code\": \"abc_123\",\n    \"creator\": {\n      \"user_num_id\": 4097,\n      \"user_id\": \"c4bd39f0573a436589714bedbcca8536\",\n      \"user_name\": \"mobile_user\",\n      \"domain_id\": \"2489d8cbba804db8bcd35384685ff3ac\",\n      \"domain_name\": \"mobile_user\",\n      \"nick_name\": \"Tom.M.Riddle\"\n    }\n  }\n}"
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
