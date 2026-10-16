# ListClusters

查看用户创建的集群列表信息。

- 云服务：CloudTable（CloudTable）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/clusters`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    分页参数，列表当前分页的数量限制，默认为10。
  --offset
    optional    integer    query    分页参数，列表的偏移量，默认值为0
```

## 请求示例

```bash
hcloud CloudTable ListClusters --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  clusters.[N].action_progress.CREATING
    string    创建集群进度，例如：29%
  clusters.[N].action_progress.GROWING
    string    扩容集群进度，例如：29%
  clusters.[N].action_progress.RESTORING
    string    恢复集群进度，例如：29%
  clusters.[N].action_progress.SNAPSHOTTING
    string    集群快照进度，例如：29%
  clusters.[N].action_progress.REPAIRING
    string    修复集群进度，例如：29%
  clusters.[N].actions.[N]
    array<string>    集群操作记录
  clusters.[N].localHdfs
    boolean    是否开启hdfs。
    - false：不开启
    - true：开启
  clusters.[N].is_show_222_version_feature
    string    是否开222版本特性。
    - false：不开启
    - true：开启
  clusters.[N].actionsCount.[N]
    array<string>    集群操作记录
  clusters.[N].support_auth
    boolean    是否支持开启认证。
    - false：不支持
    - true：支持
  clusters.[N].eps_id
    string    eps_id。
  clusters.[N].cluster_type
    string    集群类型。
  clusters.[N].order_id
    string    包周期订单号。
  clusters.[N].order_status
    string    包周期订单状态。
  clusters.[N].is_local_hdfs
    boolean    是否开启hdfs。
    - false：不开启
    - true：开启
  clusters.[N].ck_deploy_mode
    string    ClickHouse部署模式。
  clusters.[N].flavor_type_en
    string    节点磁盘类型。
  clusters.[N].enable_hot_cold_feature_cluster
    string    集群是否支持开启冷热分离。
  clusters.[N].enable_hot_cold_feature
    string    集群是否开启冷热分离。
  clusters.[N].data_flavor
    string    数据节点规格。
  clusters.[N].control_flavor
    string    数据同步节点规格。
  clusters.[N].data_node_num
    string    数据节点个数。
  clusters.[N].control_node_num
    string    数据同步节点个数。
  clusters.[N].data_node_total_storage_size
    string    数据节点磁盘容量。
  clusters.[N].control_node_total_storage_size
    string    数据同步节点磁盘容量。
  clusters.[N].cold_storage_used_size
    string    冷存储使用量。
  clusters.[N].data_node_volume_type
    string    数据节点磁盘类型。
  clusters.[N].control_node_volume_type
    string    数据同步节点磁盘类型。
  clusters.[N].auth_mode
    string    是否开启IAM权限认证。
    - false：不开启
    - true：开启
  clusters.[N].az_code
    string    集群所在的可用区（AZ)。
  clusters.[N].cluster_id
    string    集群ID，集群唯一标识。
  clusters.[N].cluster_name
    string    CloudTable集群名称。
  clusters.[N].created
    string    集群创建时间。
  clusters.[N].enable_dfv
    string    是否开启DFV。
    - false：不开启
    - true：开启
  clusters.[N].enable_free
    string    集群是否免费。
    - false：不免费
    - true：免费
  clusters.[N].enable_lemon
    string    是否开启Lemon。
    - false：不开启
    - true：开启
  clusters.[N].enable_openTSDB
    string    是否开启OpenTSDB。
    - false：不开启
    - true：开启
  clusters.[N].status
    string    集群状态：
    - 200：集群正常
    - 300：集群异常
    - 303：集群创建失败
    - 400：集群已删除
  clusters.[N].tags
    string    集群标识符。
  clusters.[N].version
    string    集群版本号。
  clusters.[N].zookeeper_link
    string    CloudTable集群ZooKeeper的链接地址。例如：cloudtable-3058-zk3-Dqcwuh6R.mycloudtable.com:2181,cloudtable-3058-zk2-TCwkZEie.mycloudtable.com:2181,cloudtable-3058-zk1-TBELUFOK.mycloudtable.com:2181
  count
    integer    查询到的集群数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "clusters": [
    {
      "action_progress": {},
      "actions": [],
      "auth_mode": "false",
      "az_code": "kvmxen.dc1",
      "cluster_id": "24cebcf3-8c51-493e-84ae-4c0bd2d2334d",
      "cluster_name": "cloudtable-3058",
      "created": "2019-02-21T01:51:49",
      "enable_dfv": "true",
      "enable_free": "false",
      "enable_lemon": "false",
      "enable_openTSDB": "false",
      "status": "200",
      "version": "v1.1.16",
      "zookeeper_link": "cloudtable-3058-zk3-Dqcwuh6R.mycloudtable.com:2181,cloudtable-3058-zk2-TCwkZEie.mycloudtable.com:2181,cloudtable-3058-zk1-TBELUFOK.mycloudtable.com:2181"
    },
    {
      "action_progress": {},
      "actions": [],
      "auth_mode": "false",
      "az_code": "kvmxen.dc1",
      "cluster_id": "8907e9cc-0e6d-4f86-a719-b7971f84ebe0",
      "cluster_name": "cloudtable-ES",
      "created": "2019-02-21T00:52:14",
      "enable_dfv": "true",
      "enable_free": "false",
      "enable_lemon": "false",
      "enable_openTSDB": "false",
      "status": "200",
      "version": "v1.1.16",
      "zookeeper_link": "cloudtable-es-zk3-iQd6HzKa.mycloudtable.com:2181,cloudtable-es-zk1-dCmsgqrb.mycloudtable.com:2181,cloudtable-es-zk2-mTR1TS4c.mycloudtable.com:2181"
    }
  ],
  "count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
