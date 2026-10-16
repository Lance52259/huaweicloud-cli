# ShowFunctionApp

查询应用程序详情（该功能目前仅支持华北-北京四、华东-上海一）

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fgs/applications/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    应用ID。
```

## 请求示例

```bash
hcloud FunctionGraph ShowFunctionApp --cli-profile=profileName --project_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    应用名称
  last_modified_time
    integer    最后修改时间
  stack_resources.physical_resource_id
    string    物理资源id
  stack_resources.physical_resource_name
    string    物理资源名称
  stack_resources.logical_resource_name
    string    逻辑资源名称
  stack_resources.logical_resource_type
    string    逻辑资源类型
  stack_resources.resource_status
    string    资源状态
  stack_resources.status_message
    string    状态信息
  stack_resources.href
    string    超链接地址
  stack_resources.display_name
    string    云服务名称
  status
    string    应用状态
  stack_name
    string    资源栈名称
  stack_id
    string    资源栈id
  repo_name
    string    存储库名称
  description
    string    应用描述
  repo.https_url
    string    http地址
  repo.web_url
    string    存储库链接
  repo.repo_status
    string    存储库状态
  repo.error_msg
    string    报错信息
  repo.project_id
    string    项目id
  pipeline_id
    string    管道id
  project_id
    string    项目id
  apig_url
    string    调用URL
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "description": "test for function application.",
  "last_modified_time": 1699356705515,
  "name": "testApplication",
  "project_id": "c53626012ba84727b938ca8bf03108ef",
  "repo": {},
  "repo_name": "",
  "stack_name": "",
  "stack_resources": null,
  "status": "repoFail"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
