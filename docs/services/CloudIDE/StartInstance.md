# StartInstance

启动IDE实例

- 云服务：CloudIDE（CloudIDE）
- 接口版本：v2
- 请求方式：`PUT /v2/instances/{{instance_id}}/runtime`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --instance_id
    required    string    path    实例id
  --plugin_enable_list.[N]
    optional    array<string>    body    插件列表
  --plugin_vars.{*}
    optional    string    body    插件参数，请注意敏感信息保护，若涉及敏感信息，请自行加密
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CloudIDE StartInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudIDE StartInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "plugin_enable_list": [
      {}
    ],
    "plugin_vars": {
      "{*}": "value"
    }
  },
  "path": {
    "instance_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CloudIDE StartInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    返回值
  status
    string    状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "zhkfjt",
  "status": "success"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 406）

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
