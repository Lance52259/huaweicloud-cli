# BatchRemovePeersFromChannel

该接口用于BCS某个组织中的节点退出某通道。当节点为通道中最后一个节点时，需要使用组织退通道的接口来将通道中的最后一个节点退出。

- 云服务：BCS（BCS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/blockchains/{{blockchain_id}}/{{channel_id}}/peers/quit`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --blockchain_id
    required    string    path    区块链服务id。可调用“查询服务实例列表”接口获取ID
  --channel_id
    required    string    path    区块链通道名称。可调用“查询实例信息”接口获取，接口返回的“channels”中的name字段值
  --org_name
    required    string    body    组织名称。仅可输入一个组织名称
  --peers
    required    integer    body    要退出的节点个数。取值范围(0, 组织中节点总数)
```

## 请求示例

1. 执行 `hcloud BCS BatchRemovePeersFromChannel --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCS BatchRemovePeersFromChannel --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "org_name": "value",
    "peers": 1
  },
  "path": {
    "blockchain_id": "value",
    "channel_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud BCS BatchRemovePeersFromChannel --cli-profile=profileName --cli-jsonInput=request.json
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
  "operation_id": "BCSSVC01-03-1617158790255323683"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "BCS.4001245",
  "error_msg": "The org name is invalid..."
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
