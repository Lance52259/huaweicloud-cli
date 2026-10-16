# ResizeCluster

该API用于变更一个指定集群的规格。

>   - 集群管理的URL格式为：https://Endpoint/uri。其中uri为资源路径，也即API访问的路径。
>   [- 使用限制请参考[变更集群规格](https://support.huaweicloud.com/usermanual-cce/cce_10_0403.html)。](tag:hws)
>   [- 使用限制请参考[变更集群规格](https://support.huaweicloud.com/intl/zh-cn/usermanual-cce/cce_10_0403.html)](tag:hws_hk)

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`POST /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/operation/resize`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
  --errorStatus
    optional    string    query    集群状态兼容Error参数，用于API平滑切换。
    兼容场景下，errorStatus为空则屏蔽Error状态为Deleting状态。
  --flavorResize
    required    string    body    **参数解释**：
    要变更的目标规格。仅支持变更集群最大节点规模，不支持变更控制节点数，且不支持降低集群规格。例如原集群规格为cce.s2.medium，仅支持变更至cce.s2.large及以上规格，不支持变更至cce.s2.small或cce.s1.medium。
    **约束限制**：
    VPC 网络模型建议集群规模为 1000 节点及以下。集群本身规模受 VPC 路由表配额上限限制，若扩容规格至cce.s2.xlarge，可能出现实际节点规模无法达到目标规模的情况。
    **取值范围**：
    - cce.s1.small: 小规模单控制节点CCE集群（最大50节点）
    - cce.s1.medium: 中等规模单控制节点CCE集群（最大200节点）
    - cce.s2.small: 小规模三控制节点CCE集群（最大50节点）
    - cce.s2.medium: 中等规模三控制节点CCE集群（最大200节点）
    - cce.s2.large: 大规模三控制节点CCE集群（最大1000节点）
    - cce.s2.xlarge: 超大规模三控制节点CCE集群（最大2000节点）
    - [cce.s3.small: 小规模五控制节点CCE集群（最大50节点）](tag:hcs,hcs_sm)
    - [cce.s3.medium: 中等规模五控制节点CCE集群（最大200节点）](tag:hcs,hcs_sm)
    - [cce.s3.large: 大规模五控制节点CCE集群（最大1000节点）](tag:hcs,hcs_sm)
    - [cce.s3.xlarge: 超大规模五控制节点CCE集群（最大2000节点）](tag:hcs,hcs_sm)
    **默认取值**：
    不涉及
    
    >    关于规格参数中的字段说明如下：
    >    - s1：单控制节点的集群，控制节点数为1。单控制节点故障后，集群将不可用，但已运行工作负载不受影响。
    >    - s2：三控制节点的集群，即高可用集群，控制节点数为3。当某个控制节点故障时，集群仍然可用。
    >    [- s3：五控制节点的集群，即超高可用集群，控制节点数为5。当某2个控制节点故障时，集群仍然可用。](tag:hcs,hcs_sm)
    >    [- dec：表示专属云的CCE集群规格。例如cce.dec.s1.small表示小规模单控制节点的专属云CCE集群（最大50节点）。](tag:hws,hws_hk)
    >    - small：表示集群支持管理的最大节点规模为50节点。
    >    - medium：表示集群支持管理的最大节点规模为200节点。
    >    - large：表示集群支持管理的最大节点规模为1000节点。
    >    - xlarge：表示集群支持管理的最大节点规模为2000节点。
  --extendParam.decMasterFlavor
    optional    string    body    **参数解释**：
    专属云CCE集群可指定控制节点的规格
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --extendParam.isAutoPay
    optional    string    body    **参数解释**：
    是否自动扣款
    **约束限制**：
    不涉及
    **取值范围**：
    - “true”：自动扣款
    - “false”：不自动扣款
    > 包周期集群时生效，不填写此参数时默认不会自动扣款。
    
    **默认取值**：
    不涉及
  --skippedTasks.[N]
    optional    array<string>    body    **参数解释**：
    该参数用于控制集群规格变更时跳过部分任务。
    **约束限制**：
    无
    **取值范围**：
    - IngressChecker: 集群规格变更时跳过Ingress与ELB配置一致性检查
    
    > - 跳过Ingress与ELB配置一致性检查可能导致业务中断，请谨慎操作！
    > - 集群不可用或者过载时，必须跳过Ingress与ELB配置一致性检查，否则会导致集群规格变更失败。[请确保变更集群规格前已按 [ELB Ingress与ELB配置不一致如何处理？](https://support.huaweicloud.com/cce_faq/cce_faq_00493.html) 指南解决一致性问题。](tag:hws)[请确保变更集群规格前已按 [ELB Ingress与ELB配置不一致如何处理？](https://support.huaweicloud.com/intl/zh-cn/cce_faq/cce_faq_00493.html) 指南解决一致性问题。](tag:hws_hk)
    
    **默认取值**：
    集群不可用时默认包含IngressChecker
```

## 请求示例

1. 执行 `hcloud CCE ResizeCluster/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCE ResizeCluster/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "extendParam": {
      "decMasterFlavor": "value",
      "isAutoPay": "value"
    },
    "flavorResize": "value",
    "skippedTasks": [
      {}
    ]
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "errorStatus": "value"
  }
}
```

```bash
hcloud CCE ResizeCluster/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  jobID
    string    **参数解释**：
    任务ID
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  orderID
    string    **参数解释**：
    包周期集群变更规格订单ID
    **约束限制**：
    v2接口不支持包周期集群规格变更
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "jobID": "13b8d958-8fcf-11ed-aef3-0255ac1001bd"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
