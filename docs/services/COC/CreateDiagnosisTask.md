# CreateDiagnosisTask

提交诊断任务。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/diagnosis/tasks`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --extra_properties.[N]
    optional    array<string>    body    适用于RDS、DMS、DCS、ELB等的额外参数（JSON字符串），该数组长度应与提交的实例数组长度对应
  --resource_ids.[N]
    optional    array<string>    body    待诊断的实例ID
  --type
    optional    string    body    被诊断实例的类型
```

## 请求示例

1. 执行 `hcloud COC CreateDiagnosisTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC CreateDiagnosisTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud COC CreateDiagnosisTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
