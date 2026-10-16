# ShowFunctionTemplate

获取指定函数模板

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fgs/templates/{{template_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --template_id
    required    string    path    指定模板id。
```

## 请求示例

```bash
hcloud FunctionGraph ShowFunctionTemplate --cli-profile=profileName --project_id=value --template_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    模板id
  type
    integer    模板类型
  title
    string    模板标题
  template_name
    string    模板名称
  description
    string    模板描述
  runtime
    string    模板执行运行时
  handler
    string    模板函数执行入口
  code_type
    string    代码类型
  code
    string    代码文件
  timeout
    integer    函数执行超时时间，超时函数将被强行停止，范围3～259200秒。
  memory_size
    integer    内存大小
  trigger_metadata_list.[N].trigger_name
    string    触发名称
  trigger_metadata_list.[N].trigger_type
    string    触发器类型
  trigger_metadata_list.[N].event_type
    string    事件类型
  trigger_metadata_list.[N].event_data
    string    事件数据
  temp_detail.input
    string    模板输入
  temp_detail.output
    string    模板输出
  temp_detail.warning
    string    警告信息
  user_data
    string    用户数据
  encrypted_user_data
    string    加密用户数据
  dependencies.[N]
    array<string>    模板所需依赖列表
  scene
    string    模板使用场景
  service
    string    模板关联云服务
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "xxxxx",
  "code_type": "inline",
  "dependencies": [],
  "description": "access service with http.",
  "encrypted_user_data": "",
  "handler": "index.handler",
  "id": "d3aa6e4c-xxxx-xxxx-9c09-5c50c4xxxxxx",
  "memory_size": 256,
  "runtime": "PHP7.3",
  "scene": "basic_function_usage",
  "service": "FunctionGraph",
  "temp_detail": {
    "input": "None",
    "output": "execution succeed: Return to access service information through http/https,",
    "warning": "1. configure the serveraddress environment variables."
  },
  "template_name": "access-service-with-http-php",
  "timeout": 30,
  "title": "access-service-with-http",
  "trigger_metadata_list": [],
  "type": 1,
  "user_data": ""
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "FSS.1059",
  "error_msg": "The function template does not exist."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
