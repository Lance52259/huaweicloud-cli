# BatchRemoveOrgsFromChannel

该接口用于BCS组织退出某通道。

- 云服务：BCS（BCS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/blockchains/{{blockchain_id}}/{{channel_id}}/orgs/quit`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --blockchain_id
    required    string    path    区块链服务id。
  --channel_id
    required    string    path    区块链通道名称。
  --org_names.[N]
    required    array<string>    body    组织名称列表
```

## 请求示例

1. 执行 `hcloud BCS BatchRemoveOrgsFromChannel --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCS BatchRemoveOrgsFromChannel --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "org_names": [
      {}
    ]
  },
  "path": {
    "blockchain_id": "value",
    "channel_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud BCS BatchRemoveOrgsFromChannel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  operation_id
    string    操作记录id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "operation_id": "BCSSVC01-06-1624275286218943067"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "BCS.4006014",
  "error_msg": "Invalid Parameter quotasType : ecs"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "BCS.4010401",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "BCS.4030403",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "BCS.4040404",
  "error_msg": "Not Found:the url is not found"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "BCS.5000500",
  "error_msg": "Internal Server Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
