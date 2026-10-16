# GetClusterFlavorSpecs

该API用于查询集群可售卖规格
> 集群管理的URL格式为：https://Endpoint/uri。其中uri为资源路径，也即API访问的路径。

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`GET /api/v2/flavor/specifications`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --clusterType
    required    string    query    **参数解释**：
    该参数用于按集群架构查询可售卖规格
    **取值范围**：
    - VirtualMachine: CCE集群
    - ARM64: 鲲鹏集群
```

## 请求示例

```bash
hcloud CCE GetClusterFlavorSpecs/v3 --cli-profile=profileName --clusterType=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  clusterFlavorSpecs.[N].name
    string    **参数解释**：
    规格名称
    **取值范围**：
    - cce.s1.small: 小规模单控制节点CCE集群（最大50节点）
    - cce.s1.medium: 中等规模单控制节点CCE集群（最大200节点）
    - cce.s2.small: 小规模三控制节点CCE集群（最大50节点）
    - cce.s2.medium: 中等规模三控制节点CCE集群（最大200节点）
    - cce.s2.large: 大规模三控制节点CCE集群（最大1000节点）
    - cce.s2.xlarge: 超大规模三控制节点CCE集群（最大2000节点）
    [- cce.s3.small: 小规模五控制节点CCE集群（最大50节点）](tag:hcs,hcs_sm)
    [- cce.s3.medium: 中等规模五控制节点CCE集群（最大200节点）](tag:hcs,hcs_sm)
    [- cce.s3.large: 大规模五控制节点CCE集群（最大1000节点）](tag:hcs,hcs_sm)
    [- cce.s3.xlarge: 超大规模五控制节点CCE集群（最大2000节点）](tag:hcs,hcs_sm)
    
    [专属云特殊规格如下：](tag:hws,hws_hk,hcs,hcs_sm)
    [- cce.dec.s1.small: 小规模单控制节点的专属云CCE集群（最大50节点）](tag:hws,hws_hk)
    [- cce.dec.s1.medium: 中等规模单控制节点的专属云CCE集群（最大200节点）](tag:hws,hws_hk)
    [- cce.dec.s1.large: 大规模单控制节点的专属云CCE集群（最大1000节点）](tag:hws,hws_hk)
    [- cce.dec.s1.xlarge: 超大规模单控制节点的专属云CCE集群（最大2000节点）](tag:hws,hws_hk)
    [- cce.dec.s2.small: 小规模三控制节点的专属云CCE集群（最大50节点）](tag:hws,hws_hk)
    [- cce.dec.s2.medium: 中等规模三控制节点的专属云CCE集群（最大200节点）](tag:hws,hws_hk)
    [- cce.dec.s2.large: 大规模三控制节点的专属云CCE集群（最大1000节点）](tag:hws,hws_hk)
    [- cce.dec.s2.xlarge: 超大规模三控制节点的专属云CCE集群（最大2000节点）](tag:hws,hws_hk)
    [- cce.dec.s3.small: 小规模五控制节点的专属云CCE集群（最大50节点）](tag:hcs,hcs_sm)
    [- cce.dec.s3.medium: 中等规模五控制节点的专属云CCE集群（最大200节点）](tag:hcs,hcs_sm)
    [- cce.dec.s3.large: 大规模五控制节点的专属云CCE集群（最大1000节点）](tag:hcs,hcs_sm)
    [- cce.dec.s3.xlarge: 超大规模五控制节点的专属云CCE集群（最大2000节点）](tag:hcs,hcs_sm)
  clusterFlavorSpecs.[N].nodeCapacity
    integer    **参数解释**：
    集群节点规模
    **取值范围**：
    - 50: 最大支持50节点
    - 200: 最大支持200节点
    - 1000: 最大支持1000节点
    - 2000: 最大支持2000节点
  clusterFlavorSpecs.[N].availableMasterFlavors.[N].name
    string    **参数解释**：
    控制节点规格
    **取值范围**：
    不涉及
  clusterFlavorSpecs.[N].availableMasterFlavors.[N].azs.[N]
    array<string>    **参数解释**：
    控制节点支持的可用区
  clusterFlavorSpecs.[N].availableMasterFlavors.[N].azFaultDomains.{*}.[N]
    array<string>    **参数解释**：
    控制节点所在可用区支持的故障域
  clusterFlavorSpecs.[N].isSoldOut
    boolean    **参数解释**：
    集群规格是否售罄
    **取值范围**：
    不涉及
  clusterFlavorSpecs.[N].isSupportMultiAZ
    boolean    **参数解释**：
    是否支持控制节点多可用区分布
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "clusterFlavorSpecs": [
    {
      "availableMasterFlavors": [
        {
          "azFaultDomains": {
            "az1": [
              "FD1",
              "FD2"
            ]
          },
          "azs": [
            "az1",
            "az2"
          ],
          "name": "ac6.4xlarge.2"
        }
      ],
      "name": "cce.s2.large",
      "nodeCapacity": 1000
    },
    {
      "isSoldOut": true,
      "isSupportMultiAZ": true,
      "name": "cce.s2.xlarge",
      "nodeCapacity": 2000
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
