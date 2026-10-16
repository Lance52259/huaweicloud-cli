# ListShipperAuthorizations

获取投递授权信息列表

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/shippers/authorizations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --auth_status
    optional    string    query    授权状态
  --destination_shipper_type
    optional    string    query    目的投递类型
  --limit
    optional    integer    query    每页数量
  --offset
    optional    integer    query    第几页
  --shipper_status
    optional    string    query    数据投递状态
  --source_region
    optional    string    query    数据源
```

## 请求示例

1. 执行 `hcloud SecMaster ListShipperAuthorizations/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListShipperAuthorizations/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "auth_status": "value",
    "destination_shipper_type": "value",
    "limit": 1,
    "offset": 1,
    "shipper_status": "value",
    "source_region": "value"
  }
}
```

```bash
hcloud SecMaster ListShipperAuthorizations/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    integer    错误码，0表示成功，其他值表示错误
  data.data.[N].authorize_status
    integer    授权状态，0-已授权，1-未授权，2-拒绝授权
  data.data.[N].data_source_query
    string    数据源查询字符串，表示数据源的路径
  data.data.[N].data_type
    integer    数据类型，具体含义根据业务定义
  data.data.[N].dataspace
    string    数据空间ID，唯一标识
  data.data.[N].id
    integer    唯一标识ID
  data.data.[N].pipe
    string    管道ID，唯一标识
  data.data.[N].region
    string    地域信息
  data.data.[N].request_time
    integer    请求时间，单位为毫秒的时间戳
  data.data.[N].handler_time
    integer    授权时间，单位为毫秒的时间戳
  data.data.[N].run_status
    integer    运行状态，具体含义根据业务定义
  data.data.[N].shipper_id
    string    船运ID，唯一标识
  data.data.[N].shipper_name
    string    船运名称
  data.data.[N].workspace
    string    工作空间ID，唯一标识
  data.limit
    integer    每页显示的记录数
  data.offset
    integer    当前页的起始偏移量
  data.total
    integer    总记录数
  msg
    string    返回的状态信息，用于描述当前请求的结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": 0,
  "data": {
    "data": [
      {
        "authorize_status": 0,
        "data_source_query": "test",
        "data_type": 0,
        "handler_time": 1756720908033,
        "id": 30,
        "region": "test-region",
        "request_time": 1749539278938,
        "run_status": 0,
        "shipper_id": "dcda642e-29bd-44c4-8ba7-cb95e55be180",
        "shipper_name": "ceshi",
        "workspace": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155"
      }
    ],
    "limit": 1,
    "offset": 0,
    "total": 1
  },
  "msg": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
