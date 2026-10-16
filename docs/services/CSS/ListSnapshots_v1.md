# ListSnapshots

该接口用于查询集群的所有快照。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/index_snapshots`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定需查询的快照所属的集群的ID。
```

## 请求示例

```bash
hcloud CSS ListSnapshots/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  backups.[N].created
    string    快照创建时间。
  backups.[N].datastore.type
    string    引擎类型，目前只支持elasticsearch。
  backups.[N].datastore.version
    string    Esasticsearch引擎版本号。详细请参考CSS[支持的集群版本](css_03_0056.xml)。
  backups.[N].description
    string    快照描述信息。
  backups.[N].id
    string    快照ID。
  backups.[N].clusterId
    string    集群ID。
  backups.[N].clusterName
    string    集群名字。
  backups.[N].name
    string    快照名称。
  backups.[N].status
    string    快照状态。
  backups.[N].backupType
    string    快照创建类型：
    - 0：表示自动创建。
    - 1：表示手动创建。
  backups.[N].backupMethod
    string    创建快照方式。
  backups.[N].backupFrequency
    string    集群快照频率。
  backups.[N].indices
    string    要备份的索引。
  backups.[N].totalShards
    integer    要备份的索引的总shard数。
  backups.[N].failedShards
    integer    备份失败的shard数。
  backups.[N].restoreStatus
    string    快照恢复的状态。
  backups.[N].startTime
    integer    快照开始执行的时间戳。
  backups.[N].endTime
    integer    快照执行结束的时间戳。
  backups.[N].bucketName
    string    保存快照数据的桶名。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "backups": [
    {
      "backupExpectedStartTime": null,
      "backupKeepDay": null,
      "backupMethod": "manual",
      "backupPeriod": null,
      "backupType": "1",
      "bucketName": "obs-b8ed",
      "clusterId": "37cb1075-c38e-4cd8-81df-442d52df3786",
      "clusterName": "Es-xfx",
      "created": "2018-03-07T07:34:47",
      "datastore": {
        "type": "elasticsearch",
        "version": "x.x.x"
      },
      "description": "",
      "endTime": 1520408412219,
      "failedShards": 0,
      "id": "e29d99c1-3d19-4ea4-ae8d-f252df76cbe9",
      "indices": ".kibanawebsite2",
      "name": "snapshot-002",
      "restoreStatus": "success",
      "startTime": 1520408087099,
      "status": "COMPLETED",
      "totalShards": 6,
      "updated": "2018-03-07T07:40:12",
      "version": "x.x.x"
    },
    {
      "backupExpectedStartTime": null,
      "backupKeepDay": null,
      "backupMethod": "manual",
      "backupPeriod": null,
      "backupType": "1",
      "bucketName": "obs-b8ed",
      "clusterId": "37cb1075-c38e-4cd8-81df-442d52df3786",
      "clusterName": "Es-xfx",
      "created": "2018-03-06T15:42:37",
      "datastore": {
        "type": "elasticsearch",
        "version": "x.x.x"
      },
      "description": "",
      "endTime": 1520351284357,
      "failedShards": 0,
      "id": "29a2254e-947f-4463-b65a-5f0b17515fae",
      "indices": ".kibana",
      "name": "snapshot-001",
      "restoreStatus": "none",
      "startTime": 1520350957275,
      "status": "COMPLETED",
      "totalShards": 1,
      "updated": "2018-03-06T15:48:04",
      "version": "x.x.x"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
