# ShowConnectionDetail

查询实例连接详情

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/connections/{{connection_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connection_id
    required    string    path    连接ID
```

## 请求示例

```bash
hcloud DAS ShowConnectionDetail --cli-profile=profileName --project_id=value --connection_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  das_conn_info.connection_id
    string    连接ID
  das_conn_info.instance_id
    string    实例ID
  das_conn_info.instance_name
    string    实例名称
  das_conn_info.network_type
    string    数据库来源类型
  das_conn_info.engine_type
    string    数据库引擎类型
  das_conn_info.datastore_version
    string    数据库版本
  das_conn_info.user_name
    string    用户名
  das_conn_info.database_name
    string    数据库名称
  das_conn_info.is_save_password
    boolean    是否保存密码
  das_conn_info.ip_address
    string    IP地址
  das_conn_info.port
    integer    端口号
  das_conn_info.remarks
    string    备注
  das_conn_info.instance_type
    string    实例类型
  das_conn_info.create_at
    integer    连接的创建时间
  das_conn_info.status
    string    状态
  das_conn_info.sql_record_flag
    boolean    sql记录开关
  das_conn_info.conn_share_type
    string    连接类型
  das_conn_info.shared_count
    integer    共享用户数
  das_conn_info.service_type
    string    服务类型
  das_conn_info.shared_user_name
    string    共享人名称
  das_conn_info.shared_user_id
    string    共享人ID
  das_conn_info.expired_time
    integer    共享过期时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
