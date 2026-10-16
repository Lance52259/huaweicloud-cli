# ListEndpointConnections

查询实例终端节点连接列表。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/vpc-endpoint/connections`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --id
    optional    string    query    终端节点的ID，唯一标识
  --limit
    optional    integer    query    每页显示的条目数量，条目数量小于等于0时，自动转换为20，条目数量大于500时，自动转换为500
  --marker_id
    optional    integer    query    终端节点的报文标识
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量小于0时，自动转换为0
  --status
    optional    string    query    终端节点的连接状态
    - pendingAcceptance 待接受
    - accepted 已接受
    - rejected 已拒绝
    - failed 失败
```

## 请求示例

1. 执行 `hcloud APIG ListEndpointConnections/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ListEndpointConnections/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "id": "value",
    "limit": 1,
    "marker_id": 1,
    "offset": 1,
    "status": "value"
  }
}
```

```bash
hcloud APIG ListEndpointConnections/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  size
    integer    本次返回的列表长度
  total
    integer    满足条件的记录数
  connections.[N].id
    string    连接编号
  connections.[N].marker_id
    integer    连接报文标识
  connections.[N].created_at
    string    连接创建时间。UTC时间，格式：YYYY-MM-DDTHH:MM:SSZ
  connections.[N].updated_at
    string    连接更新时间。UTC时间，格式：YYYY-MM-DDTHH:MM:SSZ
  connections.[N].domain_id
    string    用户的Domain ID
  connections.[N].status
    string    连接状态
    - pendingAcceptance 待接受
    - creating 创建中
    - accepted 已接受
    - rejected 已拒绝
    - failed 失败
    - deleting 删除中
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "connections": [
    {
      "created_at": "2021-04-29T02:12:44Z",
      "domain_id": "b70fde8e849b4e76a61dd8aa0ec05c81",
      "id": "76ad893c-6a1e-4055-8019-fe9c9bd3204d",
      "marker_id": 167960098,
      "status": "accepted",
      "updated_at": "2021-04-29T02:12:45Z"
    }
  ],
  "size": 1,
  "total": 2
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIC.7102",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIC.7106",
  "error_msg": "No permissions to request for the method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "APIC.7314",
  "error_msg": "Endpoint service not found"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIC.9007",
  "error_msg": "Failed to execute VCPEP request"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
