# InvokeFunction

同步调用指的是客户端请求需要明确等到响应结果，也就是说这样的请求必须得调用到用户的函数，并且等到调用完成才返回。

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/fgs/functions/{{function_urn}}/invocations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-CFF-Request-Version
    optional    string    header    返回体格式，取值v0,v1。
    v0:默认返回文本格式
    v1:默认返回json格式，sdk需要使用此值。
  --X-Cff-Instance-Memory
    optional    string    header    设置本次执行函数使用的内存规格,取值：
    128、256、512、768、1024、1280、1536、1792、2048、2560、3072、3584、4096、8192、10240
  --X-Cff-Log-Type
    optional    string    header    取值为：tail（返回函数执行后的4K日志），或者为空（不返回日志）。
  --function_urn
    required    string    path    函数的URN，详细解释见FunctionGraph函数模型的描述。
  --{*}
    optional    object    body    执行函数请求体，为json格式。
```

## 请求示例

1. 执行 `hcloud FunctionGraph InvokeFunction --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FunctionGraph InvokeFunction --skeleton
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
hcloud FunctionGraph InvokeFunction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID。
  result
    string    函数执行结果
  log
    string    函数执行返回日志
  status
    integer    函数执行返回状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"Hello message: {\"k\": \"v\"}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
