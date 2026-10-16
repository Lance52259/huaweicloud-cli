# ShowClusterFlavor

查询集群使用的规格详情。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/clusters/{{cluster_id}}/flavor`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --namespace
    optional    string    query    **参数解释**：
    命名空间，一般只填DWS。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud DWS ShowClusterFlavor --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  flavor.id
    string    **参数解释**：
    规格ID。
    **取值范围**：
    不涉及。
  flavor.spec_name
    string    **参数解释**：
    规格编码。
    **取值范围**：
    不涉及。
  flavor.current_node
    integer    **参数解释**：
    当前节点数量。
    **取值范围**：
    不涉及。
  flavor.min_node
    integer    **参数解释**：
    最小节点阈值。
    **取值范围**：
    不涉及。
  flavor.max_node
    integer    **参数解释**：
    最大节点阈值。
    **取值范围**：
    不涉及。
  flavor.classify
    string    **参数解释**：
    规格类型。
    **取值范围**：
    不涉及。
  flavor.datastore_version
    string    **参数解释**：
    数据仓库版本。
    **取值范围**：
    不涉及。
  flavor.attribute.[N].code
    string    **参数解释**：
    属性编码。
    **取值范围**：
    不涉及。
  flavor.attribute.[N].value
    string    **参数解释**：
    属性值。
    **取值范围**：
    不涉及。
  flavor.volume_node.volume_type
    string    **参数解释**：
    节点使用存储类型。
    **取值范围**：
    - SATA：普通IO。
    - SAS：高IO。
    - SSD：超高IO。
    - ESSD：极速型SSD。
    - GPSSD：通用型SSD。
  flavor.volume_node.volume_num
    integer    **参数解释**：
    节点使用的磁盘数量。
    **取值范围**：
    不涉及。
  flavor.volume_node.capacity
    integer    **参数解释**：
    节点去除副本后的有效容量。
    **取值范围**：
    不涉及。
  flavor.volume_node.volume_size
    integer    **参数解释**：
    节点存的单盘容量。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "flavor": {
    "attribute": [
      {
        "code": "cpuNum",
        "value": "4"
      },
      {
        "code": "diskType",
        "value": "SSD"
      },
      {
        "code": "ioGbSec",
        "value": ""
      },
      {
        "code": "localDisk",
        "value": "N"
      },
      {
        "code": "maxQueue",
        "value": ""
      },
      {
        "code": "memSize",
        "value": "32"
      }
    ],
    "classify": "dws",
    "current_node": 3,
    "datastore_version": "8.3.0.201",
    "id": "d60ef487-7aa8-44b7-969a-d543ddc5b96f",
    "max_node": 256,
    "min_node": 3,
    "spec_name": "dwsk2.xlarge",
    "volume_node": {
      "capacity": 100,
      "volume_num": 2,
      "volume_size": 100,
      "volume_type": "SATA"
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
