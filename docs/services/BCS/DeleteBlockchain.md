# DeleteBlockchain

删除bcs实例。包周期实例不支持

- 云服务：BCS（BCS）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/blockchains/{{blockchain_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --blockchain_id
    required    string    path    bcs 服务id
  --ief_nodes_id
    optional    string    query    IEF模式下选填：若需要删除IEF边缘集群所使用的IEF边缘节点资源，则填写IEF节点的id，否则无需填写。例如：ief_nodes_id=1356f6f0-c448-4ec2-926f-c13b026369d9，0cdacbf9-2002-41e9-8123-2fa13e8d1449
  --is_delete_ief
    optional    boolean    query    是否删除底层依赖的IEF边缘节点资源，CCE模式下不用填写，IEF模式下必填
  --is_delete_lightpeer
    optional    string    query    CCE模式下选填：是否删除LightPeer轻节点插件使用的IEF边缘节点资源，若需要删除，则填写对应的IEF编译节点名称，否则无需填写。例如：is_delete_lightpeer=ief_node_name_1,ief_node_name_2
  --is_delete_obs
    optional    boolean    query    是否删除obs，IEF模式下不用填写
  --is_delete_resource
    optional    boolean    query    是否删除底层CCE资源，IEF模式下不用填写
  --is_delete_storage
    optional    boolean    query    是否删除存储，IEF模式下不用填写
```

## 请求示例

1. 执行 `hcloud BCS DeleteBlockchain --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCS DeleteBlockchain --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "blockchain_id": "value",
    "project_id": "value"
  },
  "query": {
    "ief_nodes_id": "value",
    "is_delete_ief": true,
    "is_delete_lightpeer": "value",
    "is_delete_obs": true,
    "is_delete_resource": true,
    "is_delete_storage": true
  }
}
```

```bash
hcloud BCS DeleteBlockchain --cli-profile=profileName --cli-jsonInput=request.json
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
  "error_code": "BCS.4006014",
  "error_msg": "Invalid Parameter is_delete_obs ,must be true or false"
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
