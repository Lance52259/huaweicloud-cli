# CreateCloudTableCluster

创建一个CloudTable集群。
使用接口前，您需要先获取如下资源信息。
- 通过VPC创建或查询VPC、子网
- 通过安全组创建或查询可用的security_group_id

本接口是一个同步接口，当创建CloudTable集群成功后会返回集群id。

- 云服务：CloudTable（CloudTable）
- 接口版本：v2
- 请求方式：`POST /v3/{{project_id}}/clusters`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言类型
  --availability_zone
    required    string    body    可用区
  --cluster_info.cluster_instance_info.[N].instance_num
    required    integer    body    节点个数，hbase取值：2<=num<=10],偶数
    doris取值：be[3,100]
    fe只能是3或5，
    clickhouse取值：计算节点[2,10000],取偶数，zookeeper节点固定为3
  --cluster_info.cluster_instance_info.[N].instance_type
    required    string    body    集群节点类型，hbase有regionserver，hmaster，opentsdb等，doris有be，fe节点，clickhouse有server（计算节点），zookeeper
  --cluster_info.feature_map.{*}
    required    string    body    特性属性开关
         * 属性开关必须以enable开头，value必须为true|false
         * doris: enable_broker
         * hbase: storage_io_type（COMMON，ULTRAHIGH，两种取值），enable_open_tsdb（默认false，若为true需要在集群节点信息列表中指定tsd节点个数），enable_broker
         示例：
         "feature_map":{"enable_broker":"false"}
          "feature_map":{"enable_lemon":"false","enable_open_tsdb":"false","storage_io_type": "COMMON"}
  --cluster_name
    required    string    body    集群名字
  --datastore.type
    required    string    body    集群数据库类型
  --datastore.version
    required    string    body    controller版本号，默认1.0.6
  --nics.[N].net_id
    required    string    body    子网ID
  --nics.[N].security_group_id
    required    string    body    安全组ID
  --vpc_id
    required    string    body    虚拟私有云ID
  --cluster_info.cluster_instance_info.[N].flavor
    optional    string    body    节点规格，doris集群、clickhouse集群必选
  --cluster_info.cluster_instance_info.[N].flavor_type
    optional    string    body    节点入参类型 0：flavor模式 ，1：cu模式，doris、hbase、clickhouse都是flavor模式
  --cluster_info.cluster_instance_info.[N].volume_size
    optional    integer    body    数据盘大小，doris集群、clickhouse集群必选。
    fe[200,2000]
    be[400,10000]
    server[500,10000]
    zookeeper[200,1000]
  --cluster_info.cluster_instance_info.[N].volume_type
    optional    string    body    数据盘规格：COMMON、HIGH、ULTRAHIGH，NORMALHIGH, EXTREMEHIGH. doris集群、clickhouse集群必选
  --dbuser
    optional    string    body    type为doris时，必填项，管理账号：admin
  --dbuserpwd
    optional    string    body    type为doris时，必填项，管理账号密码
  --enterprise_project_id
    optional    string    body    企业项目ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CloudTable CreateCloudTableCluster --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudTable CreateCloudTableCluster --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "availability_zone": "cn-north-7c",
    "cluster_info": {
      "cluster_instance_info": [
        {
          "flavor": "",
          "flavor_type": "string",
          "instance_num": "",
          "instance_type": "",
          "volume_size": "",
          "volume_type": ""
        }
      ],
      "feature_map": {
        "{*}": "value"
      }
    },
    "cluster_name": "cloudtable-zym-doris-202305306",
    "datastore": {
      "type": "hbase",
      "version": "1.0.6"
    },
    "dbuser": "admin",
    "dbuserpwd": "Huawei@123",
    "enterprise_project_id": 0,
    "nics": [
      {
        "net_id": "47a5bb30-450a-4300-8949-f1e1b049305c",
        "security_group_id": "0151bc62-4016-46af-af5e-cab8d9e66382"
      }
    ],
    "vpc_id": "0c950906-8caf-4c08-862a-8abe3947b3cf"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CloudTable CreateCloudTableCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cluster_id
    string    集群ID
  jobId
    string    -
  getJobEndpoint
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cluster_id": "1a7953eb-4622-46a0-a2f5-1e4f276689f9",
  "getJobEndpoint": "/v1.0/jobs/2c9080588bfb4ecf018bfb6d38c80078e集群",
  "jobId": "2c9080588bfb4ecf018bfb6d38c80078"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
