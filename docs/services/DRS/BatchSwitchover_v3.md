# BatchSwitchover

批量主备倒换。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/jobs/batch-switchover`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型
  --jobs.[N]
    required    array<string>    body    任务id
  --is_pause_job
    optional    boolean    body    灾备倒换后是否暂停任务。默认值为false，不暂停灾备任务。
```

## 请求示例

1. 执行 `hcloud DRS BatchSwitchover/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS BatchSwitchover/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "is_pause_job": true,
    "jobs": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DRS BatchSwitchover/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].job_id
    string    任务ID
  results.[N].updated_at
    string    更新时间，格式yyyy-MM-dd'T'HH:mm:ss'Z'
  results.[N].source_db.id
    string    数据库id。
  results.[N].source_db.obj_id
    string    对象id。
  results.[N].source_db.instance_name
    string    RDS实例名称。
  results.[N].source_db.db_type
    string    数据库类型
  results.[N].source_db.db_user
    string    数据库用户。
  results.[N].source_db.db_password
    string    数据库密码。
  results.[N].source_db.manage_ip
    string    管理IP。
  results.[N].source_db.traffic_ip
    string    流量IP。
  results.[N].source_db.db_port
    integer    数据库端口。
  results.[N].source_db.region
    string    RDS实例所在region。
  results.[N].source_db.created_at
    string    创建日期，格式yyyy-MM-dd'T'HH:mm:ss'Z'
  results.[N].source_db.updated_at
    string    修改日期，格式yyyy-MM-dd'T'HH:mm:ss'Z'
  results.[N].source_db.ip
    string    迁移实例所在的私有IP。
  results.[N].source_db.public_ip
    string    迁移实例所在的公网IP。
  results.[N].source_db.az_code
    string    可用区azCode。
  results.[N].source_db.security_group_id
    string    源库所在的安全组id。
  results.[N].source_db.subnet_id
    string    源库所在的子网id。
  results.[N].source_db.vpc_id
    string    源库所在的虚拟私有云id。
  results.[N].source_db.volume_size
    integer    迁移实例的磁盘大小。
  results.[N].source_db.full_trans_user_pwd
    string    全量迁移用户密码，密文。
  results.[N].source_db.increment_trans_user_pwd
    string    增量迁移用户密码，密文。
  results.[N].source_db.ssl_link
    boolean    是否SSL安全连接。
  results.[N].source_db.ssl_cert_key
    string    SSL证书内容。
  results.[N].source_db.ssl_cert_name
    string    SSL证书名字。
  results.[N].source_db.ssl_cert_check_sum
    string    SSL证书内容checksum值。
  results.[N].source_db.ssl_cert_password
    string    SSL证书密码，密文。
  results.[N].source_db.db_version
    string    数据库版本。
  results.[N].source_db.mongo_ha_mode
    string    mongoHa模式。
    - Sharding 集群
    - ReplicaSet 副本集
    - ReplicaSingle 单节点
  results.[N].source_db.project_id
    string    RDS实例projectId。
  results.[N].source_db.cluster_mode
    string    集群模式。
    - Single：单节点RDS
    - Ha：主备RDS
    - GR：金融版RDS
    - Sharding：mongodb 集群或DDM的模式，均默认为分片
    - Sharding4.0+：mongodb 集群版本4.0+，默认为不分片
    - ReplicaSet：mongodb 副本集,Replica RDS只读副本
    - ReplicaSingle：mongodb 单节点
    - Cluster：集群
    - Independent：gaussdbv5 independent模式
    - Combined：gaussdbv5 Combined模式
    - Distributed ：分布式taurus
    - NoSharding：非集群模式
  results.[N].source_db.instance_id
    string    RDS实例id。
  results.[N].source_db.db_name
    string    Oracle服务名serviceName。
  results.[N].source_db.topic
    string    mrskafka topic名称。
  results.[N].source_db.safe_mode
    integer    MRSkafka是否开启kerberos认证
    - 0非安全认证
    - 1安全认证
  results.[N].source_db.kerberos_vo.krb5_conf_file
    string    krb5配置文件
  results.[N].source_db.kerberos_vo.key_tab_file
    string    key文件
  results.[N].source_db.kerberos_vo.domain_name
    string    域名
  results.[N].source_db.kerberos_vo.user_principal
    string    Kerberos用户对象
  results.[N].source_db.multi_write_db_id
    string    多写数据库Id。
  results.[N].target_db.id
    string    数据库id。
  results.[N].target_db.obj_id
    string    对象id。
  results.[N].target_db.instance_name
    string    RDS实例名称。
  results.[N].target_db.db_type
    string    数据库类型
  results.[N].target_db.db_user
    string    数据库用户。
  results.[N].target_db.db_password
    string    数据库密码。
  results.[N].target_db.manage_ip
    string    管理IP。
  results.[N].target_db.traffic_ip
    string    流量IP。
  results.[N].target_db.db_port
    integer    数据库端口。
  results.[N].target_db.region
    string    RDS实例所在region。
  results.[N].target_db.created_at
    string    创建日期，格式yyyy-MM-dd'T'HH:mm:ss'Z'
  results.[N].target_db.updated_at
    string    修改日期，格式yyyy-MM-dd'T'HH:mm:ss'Z'
  results.[N].target_db.ip
    string    迁移实例所在的私有IP。
  results.[N].target_db.public_ip
    string    迁移实例所在的公网IP。
  results.[N].target_db.az_code
    string    可用区azCode。
  results.[N].target_db.security_group_id
    string    源库所在的安全组id。
  results.[N].target_db.subnet_id
    string    源库所在的子网id。
  results.[N].target_db.vpc_id
    string    源库所在的虚拟私有云id。
  results.[N].target_db.volume_size
    integer    迁移实例的磁盘大小。
  results.[N].target_db.full_trans_user_pwd
    string    全量迁移用户密码，密文。
  results.[N].target_db.increment_trans_user_pwd
    string    增量迁移用户密码，密文。
  results.[N].target_db.ssl_link
    boolean    是否SSL安全连接。
  results.[N].target_db.ssl_cert_key
    string    SSL证书内容。
  results.[N].target_db.ssl_cert_name
    string    SSL证书名字。
  results.[N].target_db.ssl_cert_check_sum
    string    SSL证书内容checksum值。
  results.[N].target_db.ssl_cert_password
    string    SSL证书密码，密文。
  results.[N].target_db.db_version
    string    数据库版本。
  results.[N].target_db.mongo_ha_mode
    string    mongoHa模式。
    - Sharding 集群
    - ReplicaSet 副本集
    - ReplicaSingle 单节点
  results.[N].target_db.project_id
    string    RDS实例projectId。
  results.[N].target_db.cluster_mode
    string    集群模式。
    - Single：单节点RDS
    - Ha：主备RDS
    - GR：金融版RDS
    - Sharding：mongodb 集群或DDM的模式，均默认为分片
    - Sharding4.0+：mongodb 集群版本4.0+，默认为不分片
    - ReplicaSet：mongodb 副本集,Replica RDS只读副本
    - ReplicaSingle：mongodb 单节点
    - Cluster：集群
    - Independent：gaussdbv5 independent模式
    - Combined：gaussdbv5 Combined模式
    - Distributed ：分布式taurus
    - NoSharding：非集群模式
  results.[N].target_db.instance_id
    string    RDS实例id。
  results.[N].target_db.db_name
    string    Oracle服务名serviceName。
  results.[N].target_db.topic
    string    mrskafka topic名称。
  results.[N].target_db.safe_mode
    integer    MRSkafka是否开启kerberos认证
    - 0非安全认证
    - 1安全认证
  results.[N].target_db.kerberos_vo.krb5_conf_file
    string    krb5配置文件
  results.[N].target_db.kerberos_vo.key_tab_file
    string    key文件
  results.[N].target_db.kerberos_vo.domain_name
    string    域名
  results.[N].target_db.kerberos_vo.user_principal
    string    Kerberos用户对象
  results.[N].target_db.multi_write_db_id
    string    多写数据库Id。
  results.[N].job_direction
    string    任务方向。
    - up 入云 灾备场景时对应本云为备
    - down 出云 灾备场景时对应本云为主
    - non-dbs 自建
  results.[N].is_target_readonly
    boolean    目标库是否只读。
  results.[N].error_msg
    string    错误信息。
  results.[N].error_code
    string    错误码。
  count
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "results": [
    {
      "is_target_readonly": false,
      "job_direction": "down",
      "job_id": "8d0e8e36-a618-490d-8a46-8c61ac9jb502",
      "source_db": {
        "az_code": "az3xahz",
        "cluster_mode": "Single",
        "created_at": "2020-12-16T12:09:54Z",
        "db_name": null,
        "db_password": "******",
        "db_port": 3306,
        "db_type": "mysql",
        "db_user": "root",
        "db_version": "5.7.31",
        "full_trans_user_pwd": "******",
        "id": "2706a49b-6dd0-4b70-b2a8-36cf0034703d",
        "increment_trans_user_pwd": "******",
        "instance_id": "3efbb0f1241f429e8e1d8f99ab094c7ain01",
        "instance_name": "rds-zw-source",
        "ip": "192.168.1.144",
        "kerberos_vo": null,
        "manage_ip": null,
        "mongo_ha_mode": null,
        "multi_write_db_id": null,
        "obj_id": "0b51710fd4e54d6bb90ab91bf68f86efno01",
        "project_id": "054ba152d480d55b2f5dc0069e7ddef0",
        "public_ip": "******",
        "region": "cn-xianhz-1",
        "safe_mode": null,
        "security_group_id": "652cbe2d-d487-407e-b666-d01948b33879",
        "ssl_cert_check_sum": null,
        "ssl_cert_key": null,
        "ssl_cert_name": null,
        "ssl_cert_password": null,
        "ssl_link": false,
        "subnet_id": "c6f66ccb-be7a-499e-aa8a-1389355e67a8",
        "topic": null,
        "traffic_ip": "192.168.1.144",
        "updated_at": "2020-12-18T06:33:09Z",
        "volume_size": null,
        "vpc_id": "7c73a425-885b-4e54-a0e6-ef9ee271a1db"
      },
      "target_db": {
        "az_code": "az3xahz",
        "cluster_mode": "Single",
        "created_at": "2020-12-16T12:09:55Z",
        "db_name": null,
        "db_password": "******",
        "db_port": 3306,
        "db_type": "mysql",
        "db_user": "root",
        "db_version": "5.7.31",
        "full_trans_user_pwd": "******",
        "id": "81ca3c57-029b-4a37-8f2d-2ee5f128ef9d",
        "increment_trans_user_pwd": "******",
        "instance_id": "a3ab61173b1b4533b8c3dfc2bb3ec828in01",
        "instance_name": "rds-zw-target",
        "ip": "192.168.1.60",
        "kerberos_vo": null,
        "manage_ip": null,
        "mongo_ha_mode": null,
        "multi_write_db_id": null,
        "obj_id": "b46e908dbbb44bb3b17f0a75c908d1d7no01",
        "project_id": "054ba152d480d55b2f5dc0069e7ddef0",
        "public_ip": "******",
        "region": "cn-xianhz-1",
        "safe_mode": null,
        "security_group_id": "652cbe2d-d487-407e-b666-d01948b33879",
        "ssl_cert_check_sum": null,
        "ssl_cert_key": null,
        "ssl_cert_name": null,
        "ssl_cert_password": null,
        "ssl_link": false,
        "subnet_id": "c6f66ccb-be7a-499e-aa8a-1389355e67a8",
        "topic": null,
        "traffic_ip": "192.168.1.60",
        "updated_at": "2020-12-18T06:33:08Z",
        "volume_size": 40,
        "vpc_id": "7c73a425-885b-4e54-a0e6-ef9ee271a1db"
      },
      "updated_at": "2020-12-18T06:38:37Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
