# ListConnections

查询实例连接列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/list-connections`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --condition
    optional    string    query    数据库实例地址/实例名称/备注等关键字
  --connection_type
    optional    string    query    连接类型，NORMAL-创建的连接，SHARE-他人共享给我的连接。
  --datastore_type
    optional    string    query    数据库引擎。
  --instance_id
    optional    string    query    实例ID。
  --limit
    optional    integer    query    查询记录数。默认为100，不能为负数，最小值为1，最大值为200。
  --network_type
    optional    string    query    数据库来源
  --offset
    optional    integer    query    偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

1. 执行 `hcloud DAS ListConnections --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListConnections --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "condition": "value",
    "connection_type": "value",
    "datastore_type": "value",
    "instance_id": "value",
    "limit": 1,
    "network_type": "value",
    "offset": 1
  }
}
```

```bash
hcloud DAS ListConnections --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_record
    integer    总记录数目
  das_conn_info_list.[N].connection_id
    string    连接Id
  das_conn_info_list.[N].instance_id
    string    实例Id
  das_conn_info_list.[N].instance_name
    string    实例名称
  das_conn_info_list.[N].network_type
    string    数据库来源
  das_conn_info_list.[N].engine_type
    string    数据库引擎
  das_conn_info_list.[N].datastore_version
    string    数据存储版本
  das_conn_info_list.[N].user_name
    string    用户名
  das_conn_info_list.[N].database_name
    string    数据库名称
  das_conn_info_list.[N].is_save_password
    boolean    是否保存密码
  das_conn_info_list.[N].ip_address
    string    ip地址
  das_conn_info_list.[N].port
    integer    端口号
  das_conn_info_list.[N].remarks
    string    备注
  das_conn_info_list.[N].create_at
    integer    连接的创建时间
  das_conn_info_list.[N].status
    string    状态，NORMAL-正常，INSTANCE_DELETE-实例删除
  das_conn_info_list.[N].conn_share_type
    string    连接类型，NORMAL-正常连接，SHARE-共享连接
  das_conn_info_list.[N].shared_user_name
    string    共享人名称
  das_conn_info_list.[N].shared_user_id
    string    共享人ID
  das_conn_info_list.[N].expired_time
    integer    共享过期时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "das_conn_info_list": [
    {
      "conn_share_type": "NORMAL",
      "connection_id": "bcca4e8e-f0d8-4f96-b359-393a66d29c09",
      "create_at": 1738745756479,
      "datastore_version": "mysql 5.7.44",
      "engine_type": "mysql",
      "instance_id": "364a5d0498974d459782975e8b65bc13in01",
      "instance_name": "rds-mysql-2502",
      "ip_address": "192.168.0.204",
      "is_save_password": true,
      "network_type": "rds",
      "port": 3306,
      "status": "NORMAL",
      "user_name": "root"
    }
  ],
  "total_record": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
