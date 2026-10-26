# AsyncInvokeReservedFunction

函数异步执行并返回预留实例ID用于场景指客户端请求执行比较费时任务，不需要同步等待执行完成返回结果，该方法提前返回任务执行对应的预留实例ID, 如果预留实例有异常，可以通过该实例ID把对应实例删除（该接口主要针对白名单用户）。

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/fgs/functions/{{function_urn}}/reserved-invocations`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --function_urn
    required    string    path    函数的URN（Uniform Resource Name），唯一标识函数。
  --{*}
    optional    object    body    执行函数请求体，为json格式。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud FunctionGraph AsyncInvokeReservedFunction --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FunctionGraph AsyncInvokeReservedFunction --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud FunctionGraph AsyncInvokeReservedFunction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
