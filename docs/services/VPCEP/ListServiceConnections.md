# ListServiceConnections

查询连接当前用户下的某一个终端节点服务的连接列表。marker_id是连接的唯一标识。

- 云服务：VPCEP（VPCEP）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/vpc-endpoint-services/{{vpc_endpoint_service_id}}/connections`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vpc_endpoint_service_id
    required    string    path    终端节点服务的ID。
  --id
    optional    string    query    终端节点的ID，唯一标识。
  --limit
    optional    integer    query    查询返回终端节点服务的连接列表限制每页个数，即每页返回的个数。
    取值范围：0~1000，取值一般为10，20或者50，默认为10。
  --marker_id
    optional    string    query    终端节点的报文标识。
  --offset
    optional    integer    query    偏移量。
    偏移量为一个大于0小于终端节点服务总个数的整数，
    表示从偏移量后面的终端节点服务开始查询。
  --sort_dir
    optional    string    query    查询结果中终端节点列表的排序方式，取值为：
     - desc：降序排序
     - asc：升序排序
    默认值为desc。
  --sort_key
    optional    string    query    查询结果中终端节点列表的排序字段，取值为：
     - create_at：终端节点的创建时间
     - update_at：终端节点的更新时间
    默认值为create_at。
  --status
    optional    string    query    终端节点的连接状态。
     - pendingAcceptance：待接受
     - accepted：已接受
     - rejected：已拒绝
     - failed：失败
```

## 请求示例

1. 执行 `hcloud VPCEP ListServiceConnections --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPCEP ListServiceConnections --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "vpc_endpoint_service_id": "value"
  },
  "query": {
    "id": "value",
    "limit": 1,
    "marker_id": "value",
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value"
  }
}
```

```bash
hcloud VPCEP ListServiceConnections --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  connections.[N].id
    string    终端节点的ID，唯一标识。
  connections.[N].marker_id
    integer    终端节点的报文标识。
  connections.[N].created_at
    string    终端节点的创建时间。
    采用UTC时间格式，格式为：YYYY-MM-DDTHH:MM:SSZ
  connections.[N].updated_at
    string    终端节点的更新时间。
    采用UTC时间格式，格式为：YYYY-MM-DDTHH:MM:SSZ
  connections.[N].domain_id
    string    用户的Domain ID。
  connections.[N].error.[N].error_code
    string    错误编码。
  connections.[N].error.[N].error_message
    string    错误信息。
  connections.[N].status
    string    终端节点的连接状态。
     - pendingAcceptance：待接受
     - creating：创建中
     - accepted：已接受
     - rejected：已拒绝
     - failed：失败
     - deleting：删除中
  connections.[N].description
    string    终端节点连接描述。
  total_count
    integer    满足查询条件的终端节点总条数，不受分页（即limit、offset参数）影响。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "connections": [
    {
      "created_at": "2018-09-17T11:10:11Z",
      "domain_id": "5fc973eea581490997e82ea11a1df31f",
      "id": "adb7b229-bb11-4072-bcc0-3327cd784263",
      "marker_id": 16777510,
      "status": "accepted",
      "updated_at": "2018-09-17T11:10:12Z"
    },
    {
      "created_at": "2018-09-17T07:28:56Z",
      "domain_id": "5fc973eea581490997e82ea11a1df31f",
      "id": "fd69d29f-dc29-4a9b-80d8-b51d1e7e58ea",
      "marker_id": 16777513,
      "status": "accepted",
      "updated_at": "2018-09-17T07:28:58Z"
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
