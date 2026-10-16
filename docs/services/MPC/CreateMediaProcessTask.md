# CreateMediaProcessTask

## 典型场景 ##
  创建视频增强任务。

## 接口功能 ##
  创建视频增强任务。

## 接口约束 ##
  无。


- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/enhancements`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project_Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息, 与路径参数中的项目ID相同。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --input.bucket
    optional    string    body    OBS的bucket名称。
  --input.file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --input.location
    optional    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --input.object
    optional    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --output.bucket
    optional    string    body    OBS的bucket名称。
  --output.file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --output.location
    optional    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --output.object
    optional    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --template_id
    optional    string    body    模板ID
```

## 请求示例

1. 执行 `hcloud MPC CreateMediaProcessTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC CreateMediaProcessTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "input": {
      "bucket": "value",
      "file_name": "value",
      "location": "value",
      "object": "value"
    },
    "output": {
      "bucket": "value",
      "file_name": "value",
      "location": "value",
      "object": "value"
    },
    "template_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud MPC CreateMediaProcessTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  task_id
    string    任务Id
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "task_id": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
