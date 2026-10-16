# StartInstance

启动IDE实例

- 云服务：CloudIDE（CloudIDE）
- 接口版本：v2
- 请求方式：`PUT /v2/instances/{{instance_id}}/runtime`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --instance_id
    required    string    path    实例id
  --plugin_enable_list.[N]
    optional    array<string>    body    插件列表
  --plugin_vars.{*}
    optional    string    body    插件参数，请注意敏感信息保护，若涉及敏感信息，请自行加密
```

## 请求示例

1. 执行 `hcloud CloudIDE StartInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudIDE StartInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud CloudIDE StartInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
