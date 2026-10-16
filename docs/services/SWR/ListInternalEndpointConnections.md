# ListInternalEndpointConnections

查询内网访问连接列表

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/internal-endpoint/connections`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    企业仓库实例ID
  --id
    optional    string    query    VPC终端节点ID
  --limit
    optional    integer    query    返回条数，默认为10，最大值为1000。**注意：offset和limit参数需要配套使用。**
  --offset
    optional    integer    query    起始索引，默认为0。**注意：offset和limit参数需要配套使用。**
  --status
    optional    string    query    终端节点的连接状态。
    - pendingAcceptance:待接受
    - accepted:已接受
    - rejected:已拒绝
    - failed:失败
```

## 请求示例

1. 执行 `hcloud SWR ListInternalEndpointConnections --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR ListInternalEndpointConnections --skeleton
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
    "offset": 1,
    "status": "value"
  }
}
```

```bash
hcloud SWR ListInternalEndpointConnections --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  connections.[N].id
    string    VPC终端节点ID
  connections.[N].domain_id
    string    VPC终端节点所属的租户ID
  connections.[N].project_id
    string    VPC终端节点所属的项目ID
  connections.[N].status
    string    VPC终端节点的连接状态
    取值范围:
    - pendingAcceptance:待接受
    - creating:创建中
    - accepted:已接受
    - rejected:已拒绝
    - failed:失败
    - deleting:删除中
  connections.[N].created_at
    string    VPC终端节点的创建时间。采用UTC时间格式，格式为：YYYY-MM-DDTHH:MM:SSZ
  connections.[N].updated_at
    string    VPC终端节点的更新时间。采用UTC时间格式，格式为：YYYY-MM-DDTHH:MM:SSZ
  connections.[N].protected
    boolean    是否为保护内网访问连接；如果为true则不允许添加或者移除
  total_count
    integer    满足查询条件的连接总条数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "connections": [
    {
      "created_at": "2025-08-15T07:10:08Z",
      "domain_id": "08d353ac5800d23a0f49c019fd113760",
      "id": "ad06c122-3567-4db2-84ed-f89e946998dc",
      "project_id": "08d353ac6700d23a2f4cc019546cb084",
      "protected": false,
      "status": "accepted",
      "updated_at": "2025-08-21T03:59:56Z"
    }
  ],
  "total_count": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
