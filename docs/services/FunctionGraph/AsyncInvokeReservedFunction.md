# AsyncInvokeReservedFunction

函数异步执行并返回预留实例ID用于场景指客户端请求执行比较费时任务，不需要同步等待执行完成返回结果，该方法提前返回任务执行对应的预留实例ID, 如果预留实例有异常，可以通过该实例ID把对应实例删除（该接口主要针对白名单用户）。

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/fgs/functions/{{function_urn}}/reserved-invocations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --function_urn
    required    string    path    函数的URN（Uniform Resource Name），唯一标识函数。
  --{*}
    optional    object    body    执行函数请求体，为json格式。
```

## 请求示例

1. 执行 `hcloud FunctionGraph AsyncInvokeReservedFunction --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FunctionGraph AsyncInvokeReservedFunction --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "{*}": "value"
  },
  "path": {
    "function_urn": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud FunctionGraph AsyncInvokeReservedFunction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  instance_id
    string    预留实例id
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "instance_id": "048bad9b-96ae-45ad-8f12-4061a744ef9d"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "FSS.1051",
  "error_msg": "Not found the function"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
