# ShowClusterDetail

通过集群ID唯一标识一个集群，根据集群ID查询特定CloudTable集群的详情信息。

- 云服务：CloudTable（CloudTable）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/clusters/{{cluster_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    required    string    header    语言类型
  --cluster_id
    required    string    path    集群ID。
    
    获取方法：在ClooudTable控制台，单击要查询的集群名称进入集群详情页，获取“集群ID"。
```

## 请求示例

```bash
hcloud CloudTable ShowClusterDetail --cli-profile=profileName --project_id=value --X-Language=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  actions.[N]
    array<string>    集群当前状态列表：
    - 创建中
    - 扩容中
    - 重启中
    - 开启opentsdb
    - 扩容失败
    - 重启失败
    - 开启opentsdb失败
  datastore.version
    string    controller版本号，默认1.0.6
  datastore.type
    string    集群数据库类型
  enable_openTSDB
    boolean    是否打开openTSDB特性。
    - false：不开启
    - true：开启
  enable_lemon
    boolean    是否打开SQL查询特性。
    - false：不开启
    - true：开启
  cluster_name
    string    集群名称。
  cu_num
    string    RegionServer个数。
  tsd_num
    string    TSD节点个数。
  lemon_num
    string    Lemon节点个数。
  storage_type
    string    集群底层存储类型：
    - OBS
    - HDFS
  storage_quota
    string    集群存储配额。
  used_storage_size
    string    当前使用存储空间。
  auth_mode
    boolean    是否打开IAM认证。
    - false：不开启
    - true：开启
  enable_dfv
    boolean    是否打开dfv
  updated
    string    集群更新时间。
  created
    string    集群创建时间。
  cluster_id
    string    集群唯一标识，集群ID。
  status
    string    集群当前状态：
    - 200：集群正常
    - 300：集群异常
    - 400：集群已删除
    - 303：集群创建失败
  openTSDB_link
    string    内网OpenTSDB连接访问地址。
  tsd_public_endpoint
    string    OpenTSDB公网endpoint地址
  lemon_link
    string    内网Lemon连接访问地址。
  zookeeper_link
    string    内网ZooKeeper连接访问地址。
  hbase_public_endpoint
    string    公网HBase连接访问地址。
  is_frozen
    string    集群是否被冻结。
    - false：不冻结
    - true：冻结
  vpc_id
    string    VPC ID，创建集群节点所在的虚拟私有ID。
  sub_net_id
    string    子网ID，创建集群所在子网段。
  security_group_id
    string    安全组对应的ID。
  availability_zone
    string    集群所属的可用区。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "actions": [
    "GROWING"
  ],
  "auth_mode": false,
  "availability_zone": "可用区2",
  "cluster_id": "464d092e-b950-4f31-a904-b07c68431a78",
  "cluster_name": "cloudtable-sxh-lemon07",
  "created": "2018-12-12T07:41:19",
  "cu_num": 2,
  "datastore": {
    "type": "hbase",
    "version": "1.0.6"
  },
  "enable_lemon": true,
  "enable_openTSDB": true,
  "hbase_public_endpoint": "2c6412739e7f4258a1de2ee4dad7e758.apigw.southchina.huaweicloud.com",
  "is_frozen": "0",
  "lemon_link": "cloudtable-sxh-hba-lemon-2-1-oKGxbvrR.mycloudtable.com:8765,cloudtable-sxh-hba-lemon-3-1-mkvVSaZ2.mycloudtable.com:8765",
  "lemon_num": 4,
  "openTSDB_link": "opentsdb-pbn2zws091euf76.mycloudtable.com:4242",
  "security_group_id": "1ee23c44-9bfb-4a5e-80c7-83ad78b7aba4",
  "status": "200",
  "storage_quota": 800,
  "storage_type": "ULTRAHIGH",
  "sub_net_id": "8e8b7b75-5e55-4948-907e-79d06e18c516",
  "tsd_num": 2,
  "tsd_public_endpoint": "ac753d5bb4844f14a5d000dfe6dc366d.apigw.southchina.huaweicloud.com",
  "updated": "2018-12-12T07:41:19",
  "used_storage_size": "0.563",
  "vpc_id": "23af42c2-f57f-499f-8a2f-a934bd05b8b3",
  "zookeeper_link": "cloudtable-sxh-hbase-l07-zk1-NrHKTDDO.mycloudtable.com:2181,cloudtable-sxh-hbase-l07-zk2-MTLPWir9.mycloudtable.com:2181,cloudtable-sxh-hbase-l07-zk3-p0HFRqDR.mycloudtable.com:2181"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
