# CreateComputingResource

创建批计算资源。

- 云服务：IoTAnalytics（IoTAnalytics）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/batch-computing-resources`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --computing_resource_name
    required    string    body    新建的计算资源名称，名称只能包含数字、英文字母和下划线，但不能是纯数字，且不能以下划线开头。
  --cu_count
    required    integer    body    与计算资源绑定的最小计算单元个数。设置值当前只支持16，64，256。
  --charging_mode
    optional    integer    body    计算资源的收费模式。只能设置为“1”，表示按照CU时收费。
  --computing_resource_type
    optional    string    body    计算资源的类型。默认为sql。
  --description
    optional    string    body    计算资源的描述信息。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTAnalytics CreateComputingResource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTAnalytics CreateComputingResource --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "charging_mode": 0,
    "computing_resource_name": "string",
    "computing_resource_type": "string",
    "cu_count": 0,
    "description": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTAnalytics CreateComputingResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  computing_resource_id
    string    新增计算资源ID。
  computing_resource_name
    string    新增计算资源名称。
  computing_resource_type
    string    计算资源的类型。目前支持：sql。如果不指定，默认为sql。
  description
    string    计算资源的描述信息。
  cu_count
    integer    与计算资源绑定的最小计算单元个数。设置值当前只支持16，64，256。
  charging_mode
    integer    计算资源的收费模式。只能设置为“1”，表示按照CU时收费。
  created_time
    string    创建计算资源时间。时间格式为ISO日期时间格式yyyy-MM-dd'T'HH:mm:ss'Z'。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "charging_mode": 0,
  "computing_resource_id": "string",
  "computing_resource_name": "string",
  "computing_resource_type": "string",
  "created_time": "string",
  "cu_count": 0,
  "description": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 409）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
