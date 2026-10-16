# ImportLiveDataApiDefinitionsV2

导入自定义后端API。导入文件内容需要符合swagger标准规范，自定义扩展字段请参考用户指南的“附录：后端API的Swagger扩展定义”章节

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/apic/instances/{{instance_id}}/openapi/livedata-apis/import`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --file_name
    required    file    formData    导入自定义后端API的请求体，json或yaml格式的文件
  --api_mode
    optional    string    formData    导入模式
    - merge：当API信息定义冲突时，merge保留原有API信息
    - override：当API信息定义冲突时，override会覆盖原有API信息
  --extend_mode
    optional    string    formData    扩展信息导入模式
    - merge：当扩展信息定义冲突时，merge保留原有扩展信息
    - override：当扩展信息定义冲突时，override会覆盖原有扩展信息
```

## 请求示例

1. 执行 `hcloud ROMA ImportLiveDataApiDefinitionsV2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA ImportLiveDataApiDefinitionsV2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "api_mode": "value",
    "extend_mode": "value",
    "file_name": "path/to/file"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ROMA ImportLiveDataApiDefinitionsV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success.[N].path
    string    API请求路径
  success.[N].method
    string    API请求方法
  success.[N].action
    string    导入行为：
    - update：表示更新API
    - create：表示新建API
  success.[N].id
    string    导入成功的API编号
  failure.[N].path
    string    API请求路径
  failure.[N].error_msg
    string    导入失败的错误信息
  failure.[N].method
    string    API请求方法
  failure.[N].error_code
    string    导入失败的错误码
  swagger.id
    string    swagger文档编号
  swagger.result
    string    导入结果说明
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "failure": [
    {
      "error_code": "APIG.3314",
      "error_msg": "The backend API already exists",
      "method": "GET",
      "path": "/test/demo"
    }
  ],
  "success": [
    {
      "action": "create",
      "id": "8ae6bcafab6f49d78242bff26ad8a4f0",
      "method": "GET",
      "path": "/test"
    }
  ],
  "swagger": {}
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.3201",
  "error_msg": "The API group name already exists"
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
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "APIG.3001",
  "error_msg": "API group not found"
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
