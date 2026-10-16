# ListNodeTypes

该接口用于查询所有DWS服务支持的规格信息。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/node-types`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud DWS ListNodeTypes --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  node_types.[N].spec_name
    string    **参数解释**：
    规格名称。
    **取值范围**：
    字母、数字、小数点、下划线、短横线。
  node_types.[N].detail.[N].type
    string    **参数解释**：
    属性类型。
    **取值范围**：
    - vCPU：CPU核心数。
    - SATA：普通IO。
    - SAS：高IO。
    - SSD：超高IO。
    - ESSD：极速型SSD。
    - GPSSD：通用型SSD。
    - LOCAL_DISK：本地盘。
    - mem：内存大小。
  node_types.[N].detail.[N].value
    string    **参数解释**：
    属性值。
    **取值范围**：
    不涉及。
  node_types.[N].detail.[N].unit
    string    **参数解释**：
    属性单位。
    **取值范围**：
    当type为SATA、SAS、SSD、ESSD时，表示磁盘单位GB
  node_types.[N].id
    string    **参数解释**：
    规格ID。
    **取值范围**：
    一般为UUID。
  node_types.[N].datastore_type
    string    **参数解释**：
    产品类型。
    **取值范围**：
    - dws：云数仓。
    - hybrid：实时数仓。
  node_types.[N].architecture
    string    **参数解释**：
    架构类型。
    **取值范围**：
    - x86。
    - arm。
  node_types.[N].available_zones.[N].code
    string    **参数解释**：
    可用区ID。
    **取值范围**：
    不涉及。
  node_types.[N].available_zones.[N].status
    string    **参数解释**：
    规格可用状态。
    **取值范围**：
    - normal：可用
    - sellout：售罄
    - abandon：不可用
  node_types.[N].ram
    integer    **参数解释**：
    内存大小。单位：GB。
    **取值范围**：
    大于0的正整数。
  node_types.[N].vcpus
    integer    **参数解释**：
    CPU数量。
    **取值范围**：
    大于0的正整数。
  node_types.[N].datastores.[N].version
    string    **参数解释**：
    内核版本号。
    **取值范围**：
    数字、小数点，格式一般如 9.1.0、9.1.1.100。
  node_types.[N].datastores.[N].attachments.min_cn
    integer    **参数解释**：
    内核版本支持的最小CN。
    **取值范围**：
    大于0的正整数。
  node_types.[N].datastores.[N].attachments.max_cn
    integer    **参数解释**：
    内核版本支持的最大CN。
    **取值范围**：
    大于0的正整数。
  node_types.[N].datastores.[N].role
    string    **参数解释**：
    版本类型。
    **取值范围**：
    - STABLE：稳定版
    - PREVIEW：预览版
  node_types.[N].volume.type
    string    **参数解释**：
    磁盘类型，仅支持SSD。
    **取值范围**：
    仅支持SSD。
  node_types.[N].volume.size
    integer    **参数解释**：
    磁盘可用容量。
    **取值范围**：
    仅支持SSD。
  node_types.[N].elastic_volume_specs.[N].type
    string    **参数解释**：
    云盘存储类型。
    **取值范围**：
    - SATA：普通IO。
    - SAS：高IO。
    - SSD：超高IO。
    - ESSD：极速型SSD。
    - GPSSD：通用型SSD。
  node_types.[N].elastic_volume_specs.[N].step
    integer    **参数解释**：
    云盘容量调整步长。
    **取值范围**：
    不涉及。
  node_types.[N].elastic_volume_specs.[N].min_size
    integer    **参数解释**：
    云盘支持的最小容量。
    **取值范围**：
    不涉及。
  node_types.[N].elastic_volume_specs.[N].max_size
    integer    **参数解释**：
    云盘支持的最大容量。
    **取值范围**：
    不涉及。
  count
    integer    **参数解释**：
    规格总数
    **取值范围**：
    大于等于0的正整数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "node_types": [
    {
      "architecture": "x86",
      "available_zones": [
        {
          "code": "az1",
          "status": "normal"
        }
      ],
      "datastore_type": "dws",
      "datastores": [
        {
          "attachments": {
            "max_cn": 20,
            "min_cn": 2
          },
          "role": "STABLE",
          "version": "8.1.3.200"
        }
      ],
      "detail": [
        {
          "type": "vCPU",
          "value": "4"
        },
        {
          "type": "LOCAL_DISK",
          "unit": "GB",
          "value": "1675"
        },
        {
          "type": "mem",
          "unit": "GB",
          "value": "32"
        }
      ],
      "elastic_volume_specs": [
        {
          "max_size": 32000,
          "min_size": 100,
          "step": 100,
          "type": "SSD"
        }
      ],
      "id": "ebe532d6-665f-40e6-a4d4-3c51545b6a67",
      "ram": 32,
      "spec_name": "dws.d2.xlarge",
      "vcpus": 4,
      "volume": {
        "size": 160,
        "type": "SSD"
      }
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
