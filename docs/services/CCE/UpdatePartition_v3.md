# UpdatePartition

更新分区

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`PUT /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/partitions/{{partition_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --apiVersion
    optional    string    body    **参数解释**：
    API版本
    **约束限制**：
    固定值，不允许修改
    **取值范围**：
    不涉及
    **默认取值**：
    v3
  --kind
    optional    string    body    **参数解释**：
    API类型
    **约束限制**：
    固定值，不允许修改
    **取值范围**：
    不涉及
    **默认取值**：
    Partition
  --metadata.name
    optional    string    body    **参数解释**：
    分区名称
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.category
    optional    string    body    **参数解释**：
    可用区分类
    **约束限制**：
    不涉及
    **取值范围**：
    - Default: 中心云可用区
    - IES: 专属云可用区
    - HomeZone: 智能边缘云可用区
    **默认取值**：
    不涉及
  --spec.containerNetwork.[N].subnetID
    optional    string    body    **参数解释**：
    子网ID
    获取方法如下：
    - 方法1：登录虚拟私有云服务的控制台界面，单击VPC下的子网，进入子网详情页面，查找IPv4子网ID。
    - 方法2：通过虚拟私有云服务的查询子网列表接口查询。
      [链接请参见[查询子网列表](https://support.huaweicloud.com/api-vpc/vpc_subnet01_0003.html)。](tag:hws)
      [链接请参见[查询子网列表](https://support.huaweicloud.com/intl/zh-cn/api-vpc/vpc_subnet01_0003.html)。](tag:hws_hk)
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.hostNetwork.subnetID
    optional    string    body    **参数解释**：
    子网ID
    获取方法如下：
    - 方法1：登录虚拟私有云服务的控制台界面，单击VPC下的子网，进入子网详情页面，查找IPv4子网ID。
    - 方法2：通过虚拟私有云服务的查询子网列表接口查询。
      [链接请参见[查询子网列表](https://support.huaweicloud.com/api-vpc/vpc_subnet01_0003.html)。](tag:hws)
      [链接请参见[查询子网列表](https://support.huaweicloud.com/intl/zh-cn/api-vpc/vpc_subnet01_0003.html)。](tag:hws_hk)
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.publicBorderGroup
    optional    string    body    **参数解释**：
    群组，IES边缘场景为可用区ID，中心区统一为“center”。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud CCE UpdatePartition/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCE UpdatePartition/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "apiVersion": "value",
    "kind": "value",
    "metadata": {
      "name": "value"
    },
    "spec": {
      "category": "value",
      "containerNetwork": [
        {
          "subnetID": "value"
        }
      ],
      "hostNetwork": {
        "subnetID": "value"
      },
      "publicBorderGroup": "value"
    }
  }
}
```

```bash
hcloud CCE UpdatePartition/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  kind
    string    **参数解释**： 
    API类型 
    **约束限制**： 
    不允许修改
    **取值范围**： 
    不涉及 
    **默认取值**： 
    Partition
  apiVersion
    string    **参数解释**：
    API版本
    **约束限制**：
    不允许修改
    **取值范围**：
    不涉及
    **默认取值**：
    v3
  metadata.name
    string    **参数解释**：
    分区名称
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  metadata.creationTimestamp
    string    **参数解释**：
    创建时间
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.hostNetwork.subnetID
    string    **参数解释**：
    子网ID
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.containerNetwork.[N].subnetID
    string    **参数解释**：
    子网ID
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.publicBorderGroup
    string    **参数解释**：
    群组，IES边缘场景为可用区ID，中心区统一为“center”。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.category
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
    "publicBorderGroup": "center"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
