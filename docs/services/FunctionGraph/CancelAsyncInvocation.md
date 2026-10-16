# CancelAsyncInvocation

-| 当前仅支持参数recursive为false且force为true的函数。 在1：N的函数做并发异步调用的场景下调用停止异步请求接口时，同一函数实例同时在执行的其他请求也会被一并停止并返回4208 function invocation canceled

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/fgs/functions/{{function_urn}}/cancel`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --function_urn
    required    string    path    函数的URN，详细解释见FunctionGraph函数模型的描述。
  --request_id
    required    string    body    被停止的请求id
  --type
    optional    string    body    停止的类型
    支持recursive, force。
    recursive: 停止正在调用的子函数。
    force: 直接终止runtime。
```

## 请求示例

```bash
hcloud FunctionGraph CancelAsyncInvocation --cli-profile=profileName --project_id=value --function_urn=value --request_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "FSS.0400",
  "error_msg": "Invalid RequestId"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "FSS.0403",
  "error_msg": "invalid token"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "FSS.0404",
  "error_msg": "can not find function"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "FSS.0500",
  "error_msg": "xxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
