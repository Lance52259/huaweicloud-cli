# ListConnection

查询实例连接列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/connections`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --condition
    optional    string    query    数据库实例地址/实例名称/备注等关键字
  --connection_type
    optional    string    query    连接类型
  --curpage
    optional    string    query    页码
  --datastore_type
    optional    string    query    数据库引擎类型
  --instance_id
    optional    string    query    实例ID
  --network_type
    optional    string    query    数据库来源类型
  --perpage
    optional    string    query    每页记录数
```

## 请求示例

1. 执行 `hcloud DAS ListConnection --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListConnection --skeleton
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
    "curpage": "value",
    "datastore_type": "value",
    "instance_id": "value",
    "network_type": "value",
    "perpage": "value"
  }
}
```

```bash
hcloud DAS ListConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_record
    integer    总记录数目
  das_conn_info_list.[N].connection_id
    string    连接ID
  das_conn_info_list.[N].instance_id
    string    实例ID
  das_conn_info_list.[N].instance_name
    string    实例名称
  das_conn_info_list.[N].network_type
    string    数据库来源类型
  das_conn_info_list.[N].engine_type
    string    数据库引擎类型
  das_conn_info_list.[N].datastore_version
    string    数据库版本
  das_conn_info_list.[N].user_name
    string    用户名
  das_conn_info_list.[N].database_name
    string    数据库名称
  das_conn_info_list.[N].is_save_password
    boolean    是否保存密码
  das_conn_info_list.[N].ip_address
    string    IP地址
  das_conn_info_list.[N].port
    integer    端口号
  das_conn_info_list.[N].remarks
    string    备注
  das_conn_info_list.[N].instance_type
    string    实例类型
  das_conn_info_list.[N].create_at
    integer    连接的创建时间
  das_conn_info_list.[N].status
    string    状态
  das_conn_info_list.[N].sql_record_flag
    boolean    sql记录开关
  das_conn_info_list.[N].conn_share_type
    string    连接类型
  das_conn_info_list.[N].shared_count
    integer    共享用户数
  das_conn_info_list.[N].service_type
    string    服务类型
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
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
