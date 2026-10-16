# ListDatasourceConnections

该API用于查询该用户已创建的经典型跨源连接列表。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v2.0/{{project_id}}/datasource-connection`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --tags
    optional    string    query    标签
```

## 请求示例

```bash
hcloud DLI ListDatasourceConnections --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  connections
    array    跨源连接信息列表。
  connections.cluster_name
    string    Serverless Spark队列名称。SQL队列模式下建立的跨源连接，该字段为空。
  connections.connection_id
    string    连接ID，用于标识跨源连接的UUID。
  connections.connection_url
    string    用于建立跨源关联表时，需要使用到的连接url。
  connections.create_time
    integer    创建连接的时间。为UTC的时间戳。
  connections.destination
    string    创建连接时，用户填写的队列的访问地址。
  connections.is_success
    boolean    执行请求是否成功。“true”表示请求执行成功。
  connections.message
    string    系统提示信息，执行成功时，信息为空。
  connections.name
    string    创建连接时，用户自定义的连接名称。
  connections.process
    number    正在创建的跨源连接进度，显示0.0至1.0代表0%至100%。
  connections.queue_list
    array    当前跨源已绑定的队列名
  connections.service
    string    创建连接时，用户指定的对端服务（CloudTable/CloudTable.OpenTSDB/MRS.OpenTSDB/DWS/RDS/CSS）。
  connections.state
    string    连接状态。CREATING：跨源连接正在创建中；ACTIVE：跨源连接创建成功，与目的地址连接正常；FAILED：跨源连接创建失败；DELETED：跨源连接已被删除。
  count
    integer    总数
  is_success
    boolean    执行请求是否成功。“true”表示请求执行成功。
  message
    string    系统提示信息，执行成功时，信息可能为空。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "connections": [
    {
      "cluster_name": "string",
      "connection_id": "378eb1e6-521d-41a4-a41c-bbb58f34a6d6",
      "connection_url": "cloudtable-cf82-zk3-pa6HnHpf.cloudtable.com:2181,cloudtable-cf82-zk2-weBkIrjI.cloudtable.com:2181,cloudtable-cf82-zk1-WY09px9l.cloudtable.com:2181",
      "create_time": 1566180327674,
      "destination": "cloudtable-cf82-zk3-pa6HnHpf.cloudtable.com:2181,cloudtable-cf82-zk2-weBkIrjI.cloudtable.com:2181,cloudtable-cf82-zk1-WY09px9l.cloudtable.com:2181",
      "is_success": true,
      "message": "\"\"",
      "name": "op",
      "process": 0,
      "queue_list": [
        "string"
      ],
      "service": "CloudTable.OPENTSDB",
      "state": "CREATING"
    }
  ],
  "count": 0,
  "is_success": true,
  "message": "\"\""
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
