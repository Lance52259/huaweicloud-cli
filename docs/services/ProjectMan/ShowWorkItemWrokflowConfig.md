# ShowWorkItemWrokflowConfig

查询看板项目的工作项流转配置

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/work-items/workflow/config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --board_id
    required    string    query    看板id
```

## 请求示例

```bash
hcloud ProjectMan ShowWorkItemWrokflowConfig --cli-profile=profileName --project_id=value --board_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  workflows.[N].parent_name
    string    父状态的名称
  workflows.[N].parent_type
    string    父状态的类型
  workflows.[N].status_id
    string    状态id
  workflows.[N].name
    string    状态名称
  workflows.[N].status_type
    string    状态类型
  workflows.[N].direct_to.[N].parent_name
    string    父状态的名称
  workflows.[N].direct_to.[N].parent_type
    string    父状态的类型
  workflows.[N].direct_to.[N].status_id
    string    状态id
  workflows.[N].direct_to.[N].name
    string    状态名称
  workflows.[N].direct_to.[N].status_type
    string    状态类型
  workflows.[N].direct_to.[N].enabled
    boolean    是否已开启状态流转， true： 开启, false 没开启
  workflows.[N].direct_to.[N].parent_id
    string    父状态的uuid
  workflows.[N].assign_to
    string    处理人的uuid
  workflows.[N].comment
    string    评论内容
  workflows.[N].required_assign
    boolean    处理人是否必填
  workflows.[N].required_notes
    boolean    评论是否必填
  workflows.[N].field_type
    boolean    是否是字段值，true 处理人的信息是字段值， false 处理人的值是用户的信息,固定值
  workflows.[N].parent_id
    string    父状态的uuid
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"workflows\": [\n    {\n      \"parent_name\": \"进行中\",\n      \"parent_type\": \"IN_PROGRESS\",\n      \"status_id\": \"d25fe91f7f6b489db5f804e66ac3b360\",\n      \"name\": \"研发\",\n      \"status_type\": \"IN_PROGRESS\",\n      \"direct_to\": [\n        {\n          \"parent_name\": \"进行中\",\n          \"parent_type\": \"IN_PROGRESS\",\n          \"status_id\": \"d25fe91f7f6b489db5f804e66ac3b360\",\n          \"name\": \"研发\",\n          \"status_type\": \"IN_PROGRESS\",\n          \"enabled\": false,\n          \"parent_id\": \"beda5e42974c42a09e142faa1dc0fc98\"\n        }\n      ],\n      \"assign_to\": \"a360371833bf4c558f796fd707b44daf\",\n      \"comment\": \"A transfer to B\",\n      \"required_assign\": false,\n      \"required_notes\": false,\n      \"field_type\": false,\n      \"parent_id\": \"beda5e42974c42a09e142faa1dc0fc98\"\n    }\n  ]\n}"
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
