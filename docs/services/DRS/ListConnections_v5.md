# ListConnections

查询连接列表，可根据连接类型进行查询。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/connections`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --connection_id
    optional    string    query    连接ID。
  --create_time
    optional    string    query    时间区间用“，”分割。示例：2024-05-17T07:46:00.414Z,2024-05-20T07:46:00.999Z。
  --db_type
    optional    string    query    连接类型。
    - mysql
    - oracle
    - postgresql
    - mongodb
  --description
    optional    string    query    连接描述。
  --enterprise_project_id
    optional    string    query    企业项目ID。
  --fetch_all
    optional    boolean    query    值为“true”时会使得offset和limit参数失效并返回所有记录。
  --inst_id
    optional    string    query    云上数据库实例ID。
  --ip
    optional    string    query    连接IP。
  --limit
    optional    integer    query    查询返回记录的数量限制，默认值为10。
  --name
    optional    string    query    连接名称，忽略大小写。
  --offset
    optional    integer    query    偏移量，默认值为0，表示查询该偏移量后面的记录。
  --sort_dir
    optional    string    query    降序或升序（分别对应desc和asc，默认为“desc”）。
  --sort_key
    optional    string    query    返回结果按该关键字排序，默认为“created_at”。
    取值：name，db_type，inst_id，ip，created_at，description，tag_value
```

## 请求示例

1. 执行 `hcloud DRS ListConnections/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ListConnections/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "connection_id": "value",
    "create_time": "value",
    "db_type": "value",
    "description": "value",
    "enterprise_project_id": "value",
    "fetch_all": true,
    "inst_id": "value",
    "ip": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud DRS ListConnections/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  connections.[N].connection_id
    string    连接ID。
  connections.[N].name
    string    连接名称。
  connections.[N].create_time
    integer    连接创建时间，格式为时间戳。
  connections.[N].db_type
    string    连接类型。
    取值：mysql - postgresql - mongodb - oracle
  connections.[N].config.driver_name
    string    驱动程序名称。
  connections.[N].endpoint.id
    string    数据库信息ID。
  connections.[N].endpoint.endpoint_name
    string    数据库场景类型。取值：
    - oracle：云下自建Oracle数据库。
    - ecs_oracle：华为云ECS自建Oracle数据库。
    - cloud_gaussdbv5：华为云数据库GaussDB分布式。
    - mysql：他云/本地自建MySQL数据库。
    - ecs_mysql：华为云ECS自建MySQL数据库。
    - cloud_mysql：华为云数据库RDS for MySQL。
    - redis：云下自建Redis数据。
    - ecs_redis：华为云ECS自建Redis数据。
    - rediscluster：云下自建Redis集群数据库。
    - ecs_rediscluster：华为云ECS自建Redis集群数据库。
    - cloud_gaussdb_redis：华为云数据库GeminiDB Redis。
    - postgresql: 云下自建PostgreSQL数据库。
    - ecs_postgresql: 华为云ECS自建PostgreSQL数据库。
    - cloud_postgresql: 华为云数据库RDS for PostgreSQL。
    - mongodb: 云下自建MongoDB数据库。
    - ecs_mongodb: 华为云ECS自建MongoDB数据库。
    - cloud_mongodb: 华为云文档数据库服务DDS。
  connections.[N].endpoint.ip
    string    数据库IP。
    约束：
    - 数据库为自建MongoDB时，数据库IP与端口之间用“:”英文冒号拼接，多个值之间请用“,”英文逗号隔开，最多支持填写3个IP地址或域名。
    - 数据库为DDS实例时，数据库IP与端口之间用“:”英文冒号拼接，多个IP端口之间请用“,”英文逗号分隔。
    - 数据库为Redis集群时，请填写源端Redis集群所有分片的IP地址和对应端口，数据库IP与端口之间用“:”英文冒号拼接，多个IP端口之间请用“,”英文逗号分隔，并且推荐填写集群分片的Slave节点的IP地址。最多支持填写32个IP地址或域名，多个值之间请用英文逗号隔开。
    示例：
    - MySQL：ip
    - MongoDB：ip:port,ip:port,ip:port
    - DDS：ip:port,ip:port
     - Redis集群：ip:port,ip:port
  connections.[N].endpoint.db_port
    string    数据库端口。
    
    约束：输入范围为1-65535之间的整数。
  connections.[N].endpoint.db_user
    string    数据库用户名。
  connections.[N].endpoint.db_password
    string    数据库密码。
  connections.[N].endpoint.instance_id
    string    华为云数据库实例ID。
  connections.[N].endpoint.instance_name
    string    华为云数据库实例名称。
  connections.[N].endpoint.db_name
    string    指定数据库名称。例如：
    - oracle：serviceName.orcl。
  connections.[N].vpc.vpc_id
    string    数据库实例所在的虚拟私有云ID，获取方法如下：
    方法1：登录虚拟私有云服务的控制台界面，在虚拟私有云的详情页面查找VPC ID。
    方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询VPC列表。
  connections.[N].vpc.subnet_id
    string    数据库实例所在子网ID，获取方法如下：
    方法1：登录虚拟私有云服务的控制台界面，单击VPC下的子网，进入子网详情页面，查找网络ID。
    方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询子网列表。
  connections.[N].vpc.security_group_id
    string    数据库实例所在的安全组ID，获取方法如下：
    方法1：登录虚拟私有云服务的控制台界面，在安全组的详情页面查找安全组ID。
    方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询安全组列表。
  connections.[N].ssl.ssl_link
    boolean    是否SSL安全连接。如果数据库启用了SSL安全连接，参数值为true。
  connections.[N].ssl.ssl_cert_name
    string    SSL证书名字。
  connections.[N].ssl.ssl_cert_key
    string    SSL证书内容，用base64加密。
  connections.[N].ssl.ssl_cert_check_sum
    string    SSL证书内容checksum值，后端校验，源库安全连接必选。
  connections.[N].ssl.ssl_cert_password
    string    SSL证书密码，证书文件后缀为.p12时必填。
  connections.[N].enterprise_project_id
    string    企业项目ID。
  connections.[N].description
    string    描述。
  count
    integer    列表中的项目总数，与分页无关。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "connections": [
    {
      "connection_id": "835e1d79-24ac-411d-a1c8-22c000280659",
      "create_time": 1716879012121,
      "db_type": "mysql",
      "description": "description",
      "endpoint": {
        "db_port": "3306",
        "db_user": "root",
        "endpoint_name": "mysql",
        "ip": "127.0.0.1"
      },
      "enterprise_project_id": "0",
      "name": "DRS-mysql",
      "ssl": {
        "ssl_link": false
      }
    }
  ],
  "count": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
