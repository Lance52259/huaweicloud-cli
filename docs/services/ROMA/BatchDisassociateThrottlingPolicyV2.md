# BatchDisassociateThrottlingPolicyV2

批量解除API与流控策略的绑定关系

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/apic/instances/{{instance_id}}/throttle-bindings`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --action
    required    string    query    必须为delete
  --throttle_bindings.[N]
    optional    array<string>    body    需要解除绑定的API和流控策略绑定关系ID列表
```

## 请求示例

1. 执行 `hcloud ROMA BatchDisassociateThrottlingPolicyV2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA BatchDisassociateThrottlingPolicyV2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "throttle_bindings": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "action": "value"
  }
}
```

```bash
hcloud ROMA BatchDisassociateThrottlingPolicyV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success_count
    integer    成功解除绑定的API和流控策略绑定关系的数量
  failure.[N].bind_id
    string    解除绑定失败的API和流控策略绑定关系ID
  failure.[N].error_code
    string    解除绑定失败的错误码
  failure.[N].error_msg
    string    解除绑定失败的错误信息
  failure.[N].api_id
    string    解除绑定失败的API的ID
  failure.[N].api_name
    string    解除绑定失败的API的名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "failure": [
    {
      "bind_id": "b11e5970f732440dbea647580647d57f",
      "error_code": "APIG.3012",
      "error_msg": "The request throttling policy binding record does not exist"
    }
  ],
  "success_count": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2011",
  "error_msg": "parameter action should be \\\"delete\\\""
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
