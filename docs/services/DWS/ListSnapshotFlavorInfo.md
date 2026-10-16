# ListSnapshotFlavorInfo

根据快照ID查询规格信息。支持用来查询某个快照的规格信息，或者快照可恢复到的目标规格信息。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/snapshots/{{snapshot_id}}/flavors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --snapshot_id
    required    string    path    **参数解释**：
    快照ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --az_code
    optional    string    query    **参数解释**：
    恢复时的目标可用区，用以过滤目标可用区下可恢复的规格。
    恢复3az集群时需传递3个可用区编码，英文逗号分割（无空格）。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    快照原始集群所在可用区。
  --fine_grained_restore
    optional    boolean    query    **参数解释**：
    是否是细粒度备份恢复，用以过滤恢复时的可用规格。
    **约束限制**：
    不涉及。
    **取值范围**：
    true|false
    **默认取值**：
    false
  --type
    optional    string    query    **参数解释**：
    过滤快照规格类型，用于区分仅查询快照原始规格，还是包含可恢复的规格。
    **约束限制**：
    不涉及。
    **取值范围**：
    snapshot：仅查询快照的规格信息
    restore：同时查询恢复快照可用的规格信息
    **默认取值**：
    snapshot
```

## 请求示例

1. 执行 `hcloud DWS ListSnapshotFlavorInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS ListSnapshotFlavorInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "snapshot_id": "value"
  },
  "query": {
    "az_code": "value",
    "fine_grained_restore": true,
    "type": "value"
  }
}
```

```bash
hcloud DWS ListSnapshotFlavorInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  flavors.[N].id
    string    **参数解释**：
    规格ID。
    **取值范围**：
    不涉及。
  flavors.[N].code
    string    **参数解释**：
    规格编码。
    **取值范围**：
    不涉及。
  flavors.[N].default_capacity
    string    **参数解释**：
    规格默认容量。
    **取值范围**：
    不涉及。
  flavors.[N].classify
    string    **参数解释**：
    规格类型。
    **取值范围**：
    不涉及。
  flavors.[N].scenario
    string    **参数解释**：
    规格适用场景。
    **取值范围**：
    不涉及。
  flavors.[N].version
    string    **参数解释**：
    规格版本信息。
    **取值范围**：
    v1.0：一代规格。
    v2.0：二代规格。
  flavors.[N].status
    string    **参数解释**：
    规格状态。
    **取值范围**：
    不涉及。
  flavors.[N].attribute.[N].code
    string    **参数解释**：
    集群维度规格扩展信息编号。
    **取值范围**：
    不涉及。
  flavors.[N].attribute.[N].value
    string    **参数解释**：
    集群维度规格扩展信息值。
    **取值范围**：
    不涉及。
  flavors.[N].duplicate
    integer    **参数解释**：
    规格使用副本数量。
    **取值范围**：
    不涉及。
  flavors.[N].default_node
    integer    **参数解释**：
    默认节点数量。
    **取值范围**：
    不涉及。
  flavors.[N].min_node
    integer    **参数解释**：
    最小节点数。
    **取值范围**：
    不涉及。
  flavors.[N].max_node
    integer    **参数解释**：
    最大节点数。
    **取值范围**：
    不涉及。
  flavors.[N].product_version_list.[N].min_cn
    integer    **参数解释**：
    产品规格在该版本支持的最小CN数量。
    **取值范围**：
    不涉及。
  flavors.[N].product_version_list.[N].max_cn
    integer    **参数解释**：
    产品规格在该版本支持的最大CN数量。
    **取值范围**：
    不涉及。
  flavors.[N].product_version_list.[N].version_type
    string    **参数解释**：
    产品规格该版本支持的类型。
    **取值范围**：
    1：稳定版；
    0：最新版本。
  flavors.[N].product_version_list.[N].datastore_version
    string    **参数解释**：
    产品规格版本号名称。
    **取值范围**：
    不涉及。
  flavors.[N].flavor_id
    string    **参数解释**：
    底层规格ID。有别于id字段，一般不会用到。
    **取值范围**：
    不涉及。
  flavors.[N].flavor_code
    string    **参数解释**：
    规格的底层规格编码。
    **取值范围**：
    不涉及。
  flavors.[N].volume_num
    integer    **参数解释**：
    规格的磁盘数。
    **取值范围**：
    不涉及。
  flavors.[N].volume_used.volume_type
    string    **参数解释**：
    节点使用存储类型。
    **取值范围**：
    不同接口中此字段返回格式可能有如下几种类型。
    SAS、SSD、SATA、HIGH、ULTRAHIGH、COMMON、LOCAL_DISK
  flavors.[N].volume_used.volume_num
    integer    **参数解释**：
    节点使用的磁盘数量信息。
    **取值范围**：
    不涉及。
  flavors.[N].volume_used.capacity
    integer    **参数解释**：
    集群单节点的可用存储容量。
    **取值范围**：
    不涉及。
  flavors.[N].volume_used.volume_size
    integer    **参数解释**：
    集群节点上单数据磁盘的物理存储容量。
    **取值范围**：
    不涉及。
  count
    integer    **参数解释**：
    快照规格信息总条数。
    **取值范围**：
    大于等于0的正整数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "flavors": [
    {
      "attribute": [
        {
          "code": "maxQueue",
          "value": ""
        },
        {
          "code": "cpuNum",
          "value": "4"
        },
        {
          "code": "memSize",
          "value": "32"
        },
        {
          "code": "ioGbSec",
          "value": ""
        },
        {
          "code": "diskType",
          "value": "SSD"
        },
        {
          "code": "localDisk",
          "value": "N"
        }
      ],
      "classify": "dws",
      "code": "dws2.km1.xlarge",
      "default_capacity": "200",
      "default_node": 3,
      "duplicate": 2,
      "flavor_code": "rc6.xlarge.4",
      "flavor_id": "e7fe0f10-5ec7-45f5-8558-c8b50ad88b34",
      "id": "908c1620-4cd8-3803-9082-2b29fc966917",
      "max_node": 32,
      "min_node": 3,
      "product_version_list": [
        {
          "datastore_version": "9.1.0.215",
          "max_cn": 20,
          "min_cn": 2,
          "version_type": "1"
        }
      ],
      "scenario": "non-production",
      "status": "enable",
      "version": "v1.0",
      "volume_num": 2,
      "volume_used": {
        "capacity": 200,
        "volume_num": 2,
        "volume_size": 200,
        "volume_type": "SSD"
      }
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
