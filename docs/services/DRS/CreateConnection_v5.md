# CreateConnection

创建单个连接，该连接可以为线下自建库或云上RDS等，目前支持的数据库引擎包括MySQL、PostgreSQL、Oracle和MongoDB。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/connections`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --db_type
    required    string    body    连接类型，包含：
    - mysql
    - postgresql
    - mongodb
    - oracle
  --endpoint.db_password
    required    string    body    数据库密码。
  --endpoint.db_user
    required    string    body    数据库用户名。
  --endpoint.endpoint_name
    required    string    body    数据库场景类型。取值：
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
  --name
    required    string    body    连接名称。 约束：连接名称在4位到50位之间，不区分大小写，可以包含字母、数字、中划线或下划线，不能包括其他特殊字符。
  --cloud.az_code
    optional    string    body    数据库所在可用分区（AZ）名称。
  --cloud.project_id
    optional    string    body    租户在某一Region下的Project ID。 获取方法请参见获取项目ID。
  --cloud.region
    optional    string    body    区域ID，当数据库实例类型为ecs（华为云ECS自建数据库），cloud（华为云数据库）时为必填项。获取方法请参见地区和终端节点。
    注意：当该Region下存在子项目时，Region ID为区域项目ID与子项目ID，由“_”下划线拼接，例如：cn-north-4_abc。
  --config.driver_name
    optional    string    body    驱动程序名称。
  --description
    optional    string    body    描述，长度不能超过255个字符。
  --endpoint.db_name
    optional    string    body    指定数据库名称。例如：
    - oracle：serviceName.orcl。
  --endpoint.db_port
    optional    string    body    数据库端口。
    
    约束：输入范围为1-65535之间的整数。
  --endpoint.id
    optional    string    body    数据库信息ID。
  --endpoint.instance_id
    optional    string    body    华为云数据库实例ID。
  --endpoint.instance_name
    optional    string    body    华为云数据库实例名称。
  --endpoint.ip
    optional    string    body    数据库IP。
    约束：
    - 数据库为自建MongoDB时，数据库IP与端口之间用“:”英文冒号拼接，多个值之间请用“,”英文逗号隔开，最多支持填写3个IP地址或域名。
    - 数据库为DDS实例时，数据库IP与端口之间用“:”英文冒号拼接，多个IP端口之间请用“,”英文逗号分隔。
    - 数据库为Redis集群时，请填写源端Redis集群所有分片的IP地址和对应端口，数据库IP与端口之间用“:”英文冒号拼接，多个IP端口之间请用“,”英文逗号分隔，并且推荐填写集群分片的Slave节点的IP地址。最多支持填写32个IP地址或域名，多个值之间请用英文逗号隔开。
    示例：
    - MySQL：ip
    - MongoDB：ip:port,ip:port,ip:port
    - DDS：ip:port,ip:port
     - Redis集群：ip:port,ip:port
  --enterprise_project_id
    optional    string    body    企业项目ID。
  --ssl.ssl_cert_check_sum
    optional    string    body    SSL证书内容checksum值，后端校验，源库安全连接必选。
  --ssl.ssl_cert_key
    optional    string    body    SSL证书内容，用base64加密。
  --ssl.ssl_cert_name
    optional    string    body    SSL证书名字。
  --ssl.ssl_cert_password
    optional    string    body    SSL证书密码，证书文件后缀为.p12时必填。
  --ssl.ssl_link
    optional    boolean    body    是否SSL安全连接。如果数据库启用了SSL安全连接，参数值为true。
  --vpc.security_group_id
    optional    string    body    数据库实例所在的安全组ID，获取方法如下：
    方法1：登录虚拟私有云服务的控制台界面，在安全组的详情页面查找安全组ID。
    方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询安全组列表。
  --vpc.subnet_id
    optional    string    body    数据库实例所在子网ID，获取方法如下：
    方法1：登录虚拟私有云服务的控制台界面，单击VPC下的子网，进入子网详情页面，查找网络ID。
    方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询子网列表。
  --vpc.vpc_id
    optional    string    body    数据库实例所在的虚拟私有云ID，获取方法如下：
    方法1：登录虚拟私有云服务的控制台界面，在虚拟私有云的详情页面查找VPC ID。
    方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询VPC列表。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DRS CreateConnection/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS CreateConnection/v5 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cloud": {
      "az_code": "cn-north-4a：华北-北京四-可用区1",
      "project_id": "054ba152d480d55b2f5dc0069e7ddef0",
      "region": "cn-north-4：华北-北京四，cn-east-3：华东-上海一，cn-south-1：华南-广州"
    },
    "config": {
      "driver_name": "string"
    },
    "db_type": "mysql",
    "description": "string",
    "endpoint": {
      "db_name": "string",
      "db_password": "******",
      "db_port": "3306",
      "db_user": "root",
      "endpoint_name": "oracle",
      "id": "string",
      "instance_id": "string",
      "instance_name": "string",
      "ip": "MySQL:ip;MongoDB:ip:port,ip:port,ip:port;DDS:ip:port,ip:port;Redis集群：ip:port,ip:port;"
    },
    "enterprise_project_id": "string",
    "name": "string",
    "ssl": {
      "ssl_cert_check_sum": "string",
      "ssl_cert_key": "string",
      "ssl_cert_name": "string",
      "ssl_cert_password": "string",
      "ssl_link": true
    },
    "vpc": {
      "security_group_id": "2a1f7fc8-3307-42a7-aa6f-42c8b9b8f8c5",
      "subnet_id": "54886391-4bf0-443a-8145-e2bfacfdf5ca",
      "vpc_id": "ab155e40-35f2-4463-b22b-c67a56e2fbb9"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DRS CreateConnection/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  connection_id
    string    连接ID。
  name
    string    连接名称。
  create_time
    integer    连接创建时间，格式为时间戳。
  db_type
    string    连接类型。
    取值：mysql - postgresql - mongodb - oracle
  config.driver_name
    string    驱动程序名称。
  endpoint.id
    string    数据库信息ID。
  endpoint.endpoint_name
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
  endpoint.ip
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
  endpoint.db_port
    string    数据库端口。
    
    约束：输入范围为1-65535之间的整数。
  endpoint.db_user
    string    数据库用户名。
  endpoint.db_password
    string    数据库密码。
  endpoint.instance_id
    string    华为云数据库实例ID。
  endpoint.instance_name
    string    华为云数据库实例名称。
  endpoint.db_name
    string    指定数据库名称。例如：
    - oracle：serviceName.orcl。
  vpc.vpc_id
    string    数据库实例所在的虚拟私有云ID，获取方法如下：
    方法1：登录虚拟私有云服务的控制台界面，在虚拟私有云的详情页面查找VPC ID。
    方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询VPC列表。
  vpc.subnet_id
    string    数据库实例所在子网ID，获取方法如下：
    方法1：登录虚拟私有云服务的控制台界面，单击VPC下的子网，进入子网详情页面，查找网络ID。
    方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询子网列表。
  vpc.security_group_id
    string    数据库实例所在的安全组ID，获取方法如下：
    方法1：登录虚拟私有云服务的控制台界面，在安全组的详情页面查找安全组ID。
    方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询安全组列表。
  ssl.ssl_link
    boolean    是否SSL安全连接。如果数据库启用了SSL安全连接，参数值为true。
  ssl.ssl_cert_name
    string    SSL证书名字。
  ssl.ssl_cert_key
    string    SSL证书内容，用base64加密。
  ssl.ssl_cert_check_sum
    string    SSL证书内容checksum值，后端校验，源库安全连接必选。
  ssl.ssl_cert_password
    string    SSL证书密码，证书文件后缀为.p12时必填。
  enterprise_project_id
    string    企业项目ID。
  description
    string    描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10010065",
  "error_msg": "Connection manager name is already exists."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
