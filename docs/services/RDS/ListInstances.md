# ListInstances

查询数据库实例列表。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET 01 /v3/{{project_id}}/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --datastore_type
    optional    string    query    数据库类型，区分大小写。
    - MySQL
    - PostgreSQL
    - SQLServer
    - MariaDB
  --eps_id
    optional    string    query    企业项目id。
  --group_type
    optional    string    query    查询flexusrds实例，传flexus。其他场景不传。
  --id
    optional    string    query    实例ID。
    
    “\*”为系统保留字符，如果id是以“\*”起始，表示按照\*后面的值模糊匹配，否则，按照id精确匹配查询。不能只传入“\*”。
  --limit
    optional    integer    query    查询记录数。默认为100，不能为负数，最小值为1，最大值为100。
  --name
    optional    string    query    实例名称。
    
    “\*”为系统保留字符，如果name是以“\*”起始，表示按照\*后面的值模糊匹配，否则，按照name精确匹配查询。不能只传入“\*”。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
  --subnet_id
    optional    string    query    子网ID。
  --tags
    optional    string    query    根据实例标签键值对进行查询。 {key}表示标签键，不可以为空或重复。最大长度127个unicode字符。key不能为空或者空字符串，不能为空格，使用之前先trim前后半角空格。不能包含+/?#&=,%特殊字符。 {value}表示标签值，可以为空。最大长度255个unicode字符，使用之前先trim 前后半角空格。不能包含+/?#&=,%特殊字符。如果value为空，则表示any_value（查询任意value）。 如果同时使用多个标签键值对进行查询，中间使用逗号分隔开，最多包含10组。
  --type
    optional    string    query    按照实例类型查询。取值Single、Ha、Replica，分别对应于单实例、主备实例和只读实例。
  --vpc_id
    optional    string    query    虚拟私有云ID。
```

## 请求示例

1. 执行 `hcloud RDS ListInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "datastore_type": "value",
    "eps_id": "value",
    "group_type": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "subnet_id": "value",
    "tags": "value",
    "type": "value",
    "vpc_id": "value"
  }
}
```

```bash
hcloud RDS ListInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "backup_strategy": {
        "keep_days": 7,
        "start_time": "19:00-20:00"
      },
      "charge_info": {
        "charge_mode": "postPaid"
      },
      "created": "2018-08-20T02:33:49+0800",
      "datastore": {
        "type": "MySQL",
        "version": "5.7"
      },
      "db_user_name": "root",
      "disk_encryption_id": "",
      "enable_ssl": true,
      "enterprise_project_id": "0",
      "flavor_ref": "rds.mysql.s1.large",
      "id": "ed7cc6166ec24360a5ed5c5c9c2ed726in01",
      "maintenance_window": "02:00-06:00",
      "name": "mysql-0820-022709-01",
      "nodes": [
        {
          "availability_zone": "bbb",
          "id": "06f1c2ad57604ae89e153e4d27f4e4b8no01",
          "name": "mysql-0820-022709-01_node0",
          "role": "master",
          "status": "ACTIVE"
        }
      ],
      "port": 3306,
      "private_ips": [
        "192.168.0.142"
      ],
      "public_dns_names": [
        "example3.com.",
        "example4.com."
      ],
      "public_ips": [
        "10.154.219.187",
        "10.154.219.186"
      ],
      "read_only_by_user": false,
      "region": "aaa",
      "related_instance": [],
      "security_group_id": "38815c5c-482b-450a-80b6-0a301f2afd97",
      "status": "ACTIVE",
      "subnet_id": "45557a98-9e17-4600-8aec-999150bc4eef",
      "switch_strategy": "reliability",
      "tags": [
        {
          "key": "rds001",
          "value": "rds001"
        }
      ],
      "time_zone": "UTC",
      "type": "Single",
      "updated": "2018-08-20T02:33:50+0800",
      "volume": {
        "size": 100,
        "type": "ULTRAHIGH"
      },
      "vpc_id": "b21630c1-e7d3-450d-907d-39ef5f445ae7"
    }
  ],
  "total_count": 1
}
```
### 错误响应示例（HTTP default）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
