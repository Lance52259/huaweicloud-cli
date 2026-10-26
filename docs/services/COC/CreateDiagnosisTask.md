# CreateDiagnosisTask

提交诊断任务。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/diagnosis/tasks`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --extra_properties.[N]
    optional    array<string>    body    适用于RDS、DMS、DCS、ELB等的额外参数（JSON字符串），该数组长度应与提交的实例数组长度对应
  --resource_ids.[N]
    optional    array<string>    body    待诊断的实例ID
  --type
    optional    string    body    被诊断实例的类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud COC CreateDiagnosisTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC CreateDiagnosisTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "extra_properties": [
      {}
    ],
    "resource_ids": [
      {}
    ],
    "type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC CreateDiagnosisTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    error_code
  error_msg
    string    error_msg
  id
    string    数据
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "id": "string"
}
```
### 错误响应示例（HTTP 400）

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
