# ListFunctionTemplate

获取函数模板列表

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fgs/templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ispublic
    optional    string    query    是否为公开模板
  --marker
    optional    string    query    本次查询起始位置，默认值0
  --maxitems
    optional    string    query    每次查询获取的最大模板数量。
  --runtime
    optional    string    query    指定运行时模板
  --scene
    optional    string    query    指定场景模板
  --service
    optional    string    query    指定云服务模板
```

## 请求示例

1. 执行 `hcloud FunctionGraph ListFunctionTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FunctionGraph ListFunctionTemplate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "ispublic": "value",
    "marker": "value",
    "maxitems": "value",
    "runtime": "value",
    "scene": "value",
    "service": "value"
  }
}
```

```bash
hcloud FunctionGraph ListFunctionTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  func_templates.[N].id
    string    模板id
  func_templates.[N].type
    integer    模板类型
  func_templates.[N].title
    string    模板标题
  func_templates.[N].template_name
    string    模板名称
  func_templates.[N].description
    string    模板描述
  func_templates.[N].runtime
    string    模板执行运行时
  func_templates.[N].handler
    string    模板函数执行入口
  func_templates.[N].code_type
    string    代码类型
  func_templates.[N].code
    string    代码文件
  func_templates.[N].timeout
    integer    函数执行超时时间，超时函数将被强行停止，范围3～259200秒。
  func_templates.[N].memory_size
    integer    内存大小
  func_templates.[N].trigger_metadata_list.[N].trigger_name
    string    触发名称
  func_templates.[N].trigger_metadata_list.[N].trigger_type
    string    触发器类型
  func_templates.[N].trigger_metadata_list.[N].event_type
    string    事件类型
  func_templates.[N].trigger_metadata_list.[N].event_data
    string    事件数据
  func_templates.[N].temp_detail.input
    string    模板输入
  func_templates.[N].temp_detail.output
    string    模板输出
  func_templates.[N].temp_detail.warning
    string    警告信息
  func_templates.[N].user_data
    string    用户数据
  func_templates.[N].encrypted_user_data
    string    加密用户数据
  func_templates.[N].dependencies.[N]
    array<string>    模板所需依赖列表
  func_templates.[N].scene
    string    模板使用场景
  func_templates.[N].service
    string    模板关联云服务
  next_marker
    integer    函数下次记录读取位置。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "func_templates": [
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
  ],
  "next_marker": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
