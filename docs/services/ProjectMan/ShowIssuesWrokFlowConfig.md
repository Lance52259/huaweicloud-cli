# ShowIssuesWrokFlowConfig

查询Scrum项目的工作项流转配置

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/issues/workflow/config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --tracker_id
    required    integer    query    工作项类型id [2,3,4,5,6,7]
```

## 请求示例

```bash
hcloud ProjectMan ShowIssuesWrokFlowConfig --cli-profile=profileName --project_id=value --tracker_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  workflows.[N].id
    string    流转数据的uuid
  workflows.[N].name
    string    状态名称
  workflows.[N].status_id
    integer    状态id
  workflows.[N].direct_to.[N].id
    string    流转数据的uuid
  workflows.[N].direct_to.[N].status_id
    integer    状态id
  workflows.[N].direct_to.[N].name
    string    状态名
  workflows.[N].direct_to.[N].enabled
    boolean    是否开启流转
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"workflows\": [\n    {\n      \"id\": \"2e645dbab6874a3eafa77ef06b97ea75\",\n      \"name\": \"新建\",\n      \"status_id\": 1,\n      \"direct_to\": [\n        {\n          \"id\": \"2e645dbab6874a3eafa77ef06b97ea75\",\n          \"status_id\": 2,\n          \"name\": \"新建\",\n          \"enabled\": true\n        }\n      ]\n    }\n  ]\n}"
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
