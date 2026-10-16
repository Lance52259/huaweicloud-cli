# ImportApiDefinitionsAsync

导入API。导入文件内容需要符合swagger标准规范，API网关自定义扩展字段请参考《API网关用户指南》的“导入导出API：扩展定义”章节。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/openapi/async-import`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --file_name
    required    file    formData    导入Api的请求体，json或yaml格式的文件
  --api_mode
    optional    string    formData    导入模式
    - merge：当API信息定义冲突时，merge保留原有API信息
    - override：当API信息定义冲突时，override会覆盖原有API信息
  --extend_mode
    optional    string    formData    扩展信息导入模式
    - merge：当扩展信息定义冲突时，merge保留原有扩展信息
    - override：当扩展信息定义冲突时，override会覆盖原有扩展信息
  --group_id
    optional    string    formData    API分组编号，当is_create_group=false时为必填
  --is_create_group
    optional    boolean    formData    是否创建新分组
  --mock_mode
    optional    boolean    formData    是否开启Mock后端
  --simple_mode
    optional    boolean    formData    是否开启简易导入模式
```

## 请求示例

1. 执行 `hcloud APIG ImportApiDefinitionsAsync/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ImportApiDefinitionsAsync/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "api_mode": "value",
    "extend_mode": "value",
    "file_name": "path/to/file",
    "group_id": "value",
    "is_create_group": true,
    "mock_mode": true,
    "simple_mode": true
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud APIG ImportApiDefinitionsAsync/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  task_id
    string    任务id
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "task_id": "d9ce8c9eede54b3f841ec324fe0bfdc2"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.3603",
  "error_msg": "The input data is too long"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
