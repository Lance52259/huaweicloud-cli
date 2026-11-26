# ListPartitions

获取分区列表

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`GET /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/partitions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
```

## 请求示例

```bash
hcloud CCE ListPartitions/v3 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  kind
    string    **参数解释**：
    API类型
    **约束限制**：
    固定值，不允许修改
    **取值范围**：
    不涉及
    **默认取值**：
    List
  apiVersion
    string    **参数解释**：
    API版本
    **约束限制**：
    固定值，不允许修改
    **取值范围**：
    不涉及
    **默认取值**：
    v3
  items.[N].kind
    string    **参数解释**： 
    API类型 
    **约束限制**： 
    不允许修改
    **取值范围**： 
    不涉及 
    **默认取值**： 
    Partition
  items.[N].apiVersion
    string    **参数解释**：
    API版本
    **约束限制**：
    不允许修改
    **取值范围**：
    不涉及
    **默认取值**：
    v3
  items.[N].metadata.name
    string    **参数解释**：
    分区名称
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  items.[N].metadata.creationTimestamp
    string    **参数解释**：
    创建时间
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  items.[N].spec.hostNetwork.subnetID
    string    **参数解释**：
    子网ID
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  items.[N].spec.containerNetwork.[N].subnetID
    string    **参数解释**：
    子网ID
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  items.[N].spec.publicBorderGroup
    string    **参数解释**：
    群组，IES边缘场景为可用区ID，中心区统一为“center”。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  items.[N].spec.category
    string    **参数解释**：
    可用区分类
    **约束限制**：
    不涉及
    **取值范围**：
    - Default: 中心云可用区
    - IES: 专属云可用区
    - HomeZone: 智能边缘云可用区
    
    **默认取值**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiVersion": "v3",
  "items": [
    {
      "apiVersion": "v3",
      "kind": "Partition",
      "metadata": {
        "creationTimestamp": "2000-1-1 00:00:35.451967 +0000 UTC",
        "name": "partitionName"
      },
      "spec": {
        "category": "Default",
        "containerNetwork": [
          {
            "subnetID": "subnetID"
          }
        ],
        "hostNetwork": {
          "subnetID": "subnetID"
        },
        "publicBorderGroup": "publicBorderGroup"
      }
    }
  ],
  "kind": "List"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
