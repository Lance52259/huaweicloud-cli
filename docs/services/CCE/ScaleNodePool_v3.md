# ScaleNodePool

该API用于伸缩指定的节点池
> 集群管理的URL格式为：https://Endpoint/uri。其中uri为资源路径，也即API访问的路径


- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`POST /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/nodepools/{{nodepool_id}}/operation/scale`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
  --nodepool_id
    required    string    path    节点池ID
  --apiVersion
    required    string    body    API版本，固定值“v3”。
  --kind
    required    string    body    API类型，固定值“NodePool”。
  --spec.desiredNodeCount
    required    integer    body    **参数解释**：
    节点池的预期总数量。执行扩容操作时，需将当前节点数与扩容数量相加；执行缩容操作时，需从当前节点数中减去缩容数量。
    **约束限制**：
    必填参数，如果省略则默认值为0，会导致删除节点池伸缩组下的所有节点
    **取值范围**：
    0或正整数
    **默认取值**：
    0
  --spec.scaleGroups.[N]
    required    array<string>    body    伸缩组名称
  --spec.options.billingConfigOverride.billingMode
    optional    integer    body    **参数解释**：
    节点计费类型
    **约束限制**：
    选填参数，不填表示使用节点池默认计费配置
    **取值范围**：
    - 0：按需
    - 1：包周期
    **默认取值**：
    不涉及
  --spec.options.billingConfigOverride.extendParam.isAutoPay
    optional    boolean    body    是否自动付费，可选参数，如果不填写，以节点池isAutoPay属性为准。
  --spec.options.billingConfigOverride.extendParam.isAutoRenew
    optional    boolean    body    是否自动续费，可选参数，如果不填写，以节点池isAutoRenew属性为准。
  --spec.options.billingConfigOverride.extendParam.periodNum
    optional    integer    body    包周期时长, 包月1-9, 包年1-3
  --spec.options.billingConfigOverride.extendParam.periodType
    optional    string    body    包周期类型, year(包年), month(包月)
  --spec.options.scalableChecking
    optional    string    body    扩容状态检查策略: instant(同步检查), async(异步检查)。默认同步检查instant
  --spec.options.scalePolicy
    optional    string    body    **参数解释**：
    扩容的策略，允许为空，该参数scaleGroups传多项时有效。
    **约束限制**：
    不涉及
    **取值范围**：
    - AZBalance：AZ优先策略，扩容节点池时，系统会使各个AZ间的节点数尽可能的均衡，规格会在所选伸缩组中随机指定。该策略适用于对节点成本和可用区无特殊要求的场景，优点是配置简便、降低单点故障风险。注意：如果某个AZ资源不足，该AZ期望的扩容节点会向其他AZ扩容，可能会使AZ间节点不均衡。如需解决该问题，可在该AZ资源充足时尝试再次扩容。
      > 在ECS资源充足情况下，多伸缩组AZ优先策略（AZBalance）扩容示例如下：初始节点数为flavor1-az1: 5，flavor2-az1: 5，flavor3-az2: 0。扩容10个节点时，az1分配0个，az2分配10个，最终节点数为flavor1-az1: 5，flavor2-az1: 5，flavor3-az2: 10。扩容20个节点时，az1分配5个，az2分配15个，最终节点数为flavor1-az1: 7（或8），flavor2-az1: 8（或7），flavor3-az2: 15。
    - Random：随机策略，扩容节点池时，系统会从下发的规格scaleGroups列表中随机选择伸缩组扩容（优先会对各伸缩组平均分配）。
    
    **默认取值**：
    Random
```

## 请求示例

1. 执行 `hcloud CCE ScaleNodePool/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCE ScaleNodePool/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "apiVersion": "value",
    "kind": "value",
    "spec": {
      "desiredNodeCount": 1,
      "options": {
        "billingConfigOverride": {
          "billingMode": 1,
          "extendParam": {
            "isAutoPay": true,
            "isAutoRenew": true,
            "periodNum": 1,
            "periodType": "value"
          }
        },
        "scalableChecking": "value",
        "scalePolicy": "value"
      },
      "scaleGroups": [
        {}
      ]
    }
  },
  "path": {
    "cluster_id": "value",
    "nodepool_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CCE ScaleNodePool/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  orderID
    string    **参数解释**：
    订单ID，仅扩容包周期节点时返回
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "orderID": "CS2504231542LJVS6"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
