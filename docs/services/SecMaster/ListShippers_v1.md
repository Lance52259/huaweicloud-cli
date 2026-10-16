# ListShippers

查询投递信息

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/shippers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --create_time
    optional    string    query    创建时间
  --dataspace_id
    optional    string    query    数据空间ID
  --destination_shipper_type
    optional    string    query    目的投递类型
  --limit
    optional    integer    query    每页数量
  --offset
    optional    integer    query    第几页
  --pipe_id
    optional    string    query    管道ID
  --shipper_consumption_type
    optional    string    query    数据源消费类型
  --shipper_name
    optional    string    query    投递名称
  --shipper_source_region
    optional    string    query    数据源区域
  --shipper_source_strategy
    optional    string    query    数据源消费策略
  --shipper_status
    optional    string    query    数据投递状态
```

## 请求示例

1. 执行 `hcloud SecMaster ListShippers/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListShippers/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "create_time": "value",
    "dataspace_id": "value",
    "destination_shipper_type": "value",
    "limit": 1,
    "offset": 1,
    "pipe_id": "value",
    "shipper_consumption_type": "value",
    "shipper_name": "value",
    "shipper_source_region": "value",
    "shipper_source_strategy": "value",
    "shipper_status": "value"
  }
}
```

```bash
hcloud SecMaster ListShippers/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    integer    错误码，0表示成功，其他值表示错误
  data.data.[N].consumption_type
    integer    消费类型，具体含义根据业务定义
  data.data.[N].create_time
    integer    创建时间，单位为毫秒的时间戳
  data.data.[N].dataspace_id
    string    数据空间ID，唯一标识
  data.data.[N].dataspace_name
    string    数据空间名称
  data.data.[N].domain_id
    string    域ID，唯一标识
  data.data.[N].id
    integer    唯一标识ID
  data.data.[N].pipe_id
    string    管道ID，唯一标识
  data.data.[N].pipe_name
    string    管道名称
  data.data.[N].project_id
    string    项目ID，唯一标识
  data.data.[N].shipper_destination.data_param
    string    数据参数，通常为JSON格式
  data.data.[N].shipper_destination.data_type
    integer    数据类型，具体含义根据业务定义
  data.data.[N].shipper_destination.dataspace
    string    数据空间ID
  data.data.[N].shipper_destination.dataspace_name
    string    数据空间名称
  data.data.[N].shipper_destination.destination_info
    string    目的详细信息
  data.data.[N].shipper_destination.id
    integer    唯一标识ID
  data.data.[N].shipper_destination.identity
    string    身份标识
  data.data.[N].shipper_destination.pipe
    string    管道ID
  data.data.[N].shipper_destination.pipe_name
    string    管道名称
  data.data.[N].shipper_destination.region
    string    地域信息
  data.data.[N].shipper_destination.type
    integer    类型码，具体含义根据业务定义
  data.data.[N].shipper_destination.workspace
    string    工作空间ID
  data.data.[N].shipper_destination.workspace_name
    string    工作空间名称
  data.data.[N].shipper_id
    string    船运ID，唯一标识
  data.data.[N].shipper_name
    string    船运名称
  data.data.[N].shipper_source.data_type
    integer    数据类型，具体含义根据业务定义
  data.data.[N].shipper_source.dataspace
    string    数据空间ID
  data.data.[N].shipper_source.dataspace_name
    string    数据空间名称
  data.data.[N].shipper_source.id
    integer    唯一标识ID
  data.data.[N].shipper_source.identity
    string    身份标识
  data.data.[N].shipper_source.pipe
    string    管道ID
  data.data.[N].shipper_source.pipe_name
    string    管道名称
  data.data.[N].shipper_source.region
    string    地域信息
  data.data.[N].shipper_source.type
    integer    类型码，具体含义根据业务定义
  data.data.[N].shipper_source.workspace
    string    工作空间ID
  data.data.[N].shipper_source.workspace_name
    string    工作空间名称
  data.data.[N].status
    integer    状态码，具体含义根据业务定义
  data.data.[N].update_time
    integer    更新时间，单位为毫秒的时间戳
  data.data.[N].version
    string    版本信息
  data.data.[N].workspace_id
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
        "consumption_type": 0,
        "create_time": 1749539278902,
        "domain_id": "0996e744f600f3180f34c014f001b7c0",
        "id": 37,
        "project_id": "c796dfc5f1644915ae072b7642a2cd93",
        "shipper_destination": {
          "data_type": 0,
          "destination_info": "test",
          "id": 92,
          "identity": "table-strategy",
          "region": "test-region",
          "type": 1,
          "workspace": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155",
          "workspace_name": "test"
        },
        "shipper_id": "dcda642e-29bd-44c4-8ba7-cb95e55be180",
        "shipper_name": "ceshi",
        "shipper_source": {
          "data_type": 0,
          "id": 91,
          "identity": "table-strategy",
          "region": "test-region",
          "type": 0,
          "workspace": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155",
          "workspace_name": "test"
        },
        "status": 0,
        "update_time": 1749539278902,
        "version": "v2",
        "workspace_id": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155"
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
