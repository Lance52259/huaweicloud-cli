# AsyncInvokeFunction

异步执行函数。

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/fgs/functions/{{function_urn}}/invocations-async`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Cff-Instance-Memory
    optional    string    header    设置本次执行函数使用的内存规格,取值：
    128、256、512、768、1024、1280、1536、1792、2048、2560、3072、3584、4096、8192、10240
  --function_urn
    required    string    path    函数的URN，详细解释见FunctionGraph函数模型的描述。
  --{*}
    optional    object    body    执行函数请求体，为json格式。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud FunctionGraph AsyncInvokeFunction --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FunctionGraph AsyncInvokeFunction --skeleton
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
hcloud FunctionGraph AsyncInvokeFunction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  request_id
    string    请求ID。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "request_id": "1167bf8c-87b0-43ab-8f5f-26b16c64f252"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
