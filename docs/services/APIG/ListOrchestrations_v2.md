# ListOrchestrations

查询编排规则列表

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/orchestrations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --limit
    optional    integer    query    每页显示的条目数量，条目数量小于等于0时，自动转换为20，条目数量大于500时，自动转换为500
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量小于0时，自动转换为0
  --orchestration_id
    optional    string    query    编排规则编号。
    
    支持指定多个编号作为查询条件，多个参数之间使用“,”隔开，支持的查询参数个数与api允许绑定的参数规则上限保持一致，具体请参考产品介绍的“配额说明”章节。
  --orchestration_name
    optional    string    query    编排规则名称。
  --precise_search
    optional    string    query    指定需要精确匹配查找的参数名称，多个参数需要支持精确匹配时参数之间使用“,”隔开。当前仅支持orchestration_name。
```

## 请求示例

1. 执行 `hcloud APIG ListOrchestrations/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ListOrchestrations/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "orchestration_id": "value",
    "orchestration_name": "value",
    "precise_search": "value"
  }
}
```

```bash
hcloud APIG ListOrchestrations/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  size
    integer    本次返回的列表长度
  total
    integer    满足条件的记录数
  orchestrations.[N]
    array<string>    编排规则基本信息详情。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "orchestrations": [
    {
      "orchestration_create_time": "2023-07-02T12:31:23.353Z",
      "orchestration_id": "76545e81d9cb4424bf704ef2b0ac7600",
      "orchestration_mapped_param": {
        "mapped_param_location": "header",
        "mapped_param_name": "shared-tag",
        "mapped_param_type": "number"
      },
      "orchestration_name": "orchestration_demo_1",
      "orchestration_strategy": "list",
      "orchestration_update_time": "2023-07-02T13:31:23.353Z"
    },
    {
      "orchestration_create_time": "2023-07-02T12:31:23.353Z",
      "orchestration_id": "yt655e81d9cb4424bf704ef2b0ac7600",
      "orchestration_mapped_param": {
        "mapped_param_location": "header",
        "mapped_param_name": "shared-tag",
        "mapped_param_type": "number"
      },
      "orchestration_name": "orchestration_demo_2",
      "orchestration_strategy": "range",
      "orchestration_update_time": "2023-07-02T13:31:23.353Z"
    }
  ],
  "size": 2,
  "total": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:instance_id. Please refer to the support documentation"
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
  "error_code": "APIG.3030",
  "error_msg": "The instance does not exist;id:f0fa1789-3b76-433b-a787-9892951c620ec"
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
