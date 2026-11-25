# UpdatePartition

更新分区

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`PUT /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/partitions/{{partition_name}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
  --partition_name
    required    string    path    **参数解释**：
    分区名称
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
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

1. **获取操作参数JSON骨架**

执行 `hcloud CCE UpdatePartition/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCE UpdatePartition/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "apiVersion": "v3",
    "kind": "Partition",
    "metadata": {
      "name": "partitionName"
    },
    "spec": {
      "category": "category",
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
  },
  "path": {
    "cluster_id": "value",
    "partition_name": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CCE UpdatePartition/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
