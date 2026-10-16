# UpgradeAutopilotCluster

集群升级。
> - 集群升级涉及多维度的组件升级操作，强烈建议统一通过CCE控制台执行交互式升级，降低集群升级过程的业务意外受损风险；
> - 当前集群升级相关接口受限开放。


- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`POST /autopilot/v3/projects/{{project_id}}/clusters/{{cluster_id}}/operation/upgrade`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
  --metadata.apiVersion
    required    string    body    **参数解释：**
    API版本，固定值"v3"，该值不可修改。
    **约束限制：**
    该值不可修改
    **取值范围：**
    - v3
    
    **默认取值：**
    v3
  --metadata.kind
    required    string    body    **参数解释：**
    API类型，固定值"UpgradeTask"，该值不可修改。
    **约束限制：**
    该值不可修改
    **取值范围：**
    - UpgradeTask
    
    **默认取值：**
    UpgradeTask
  --spec.clusterUpgradeAction.addons.[N].addonTemplateName
    optional    string    body    **参数解释：**
    CCE插件名称
    **约束限制：**
    不涉及
    **取值范围：**
    集群中已安装的插件名称。[集群中已安装插件详情见[获取AddonInstance列表](https://support.huaweicloud.com/api-cce/cce_02_0326.html)](tag:hws)
    **默认取值：**
    不涉及
  --spec.clusterUpgradeAction.addons.[N].operation
    optional    string    body    **参数解释：**
    升级插件的执行动作
    **约束限制：**
    不涉及
    **取值范围：**
    - patch：表示升级插件版本
    
    **默认取值：**
    不涉及
  --spec.clusterUpgradeAction.addons.[N].values
    optional    object    body    **参数解释：**
    插件参数列表，Key:Value格式。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --spec.clusterUpgradeAction.addons.[N].version
    optional    string    body    **参数解释：**
    目标插件版本号
    **约束限制：**
    目标插件版本必须与目标集群版本配套。[集群版本配套关系见[查询AddonTemplates列表](https://support.huaweicloud.com/api-cce/cce_02_0321.html)](tag:hws)
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --spec.clusterUpgradeAction.agencyName
    optional    string    body    **参数解释：**
    指定集群使用的委托。该委托用于生成集群中组件使用的临时访问凭证，在集群中自动创建其他相关云服务的资源时会使用该委托权限。
    当不传时，集群将优先继承原有配置，若原先未配置，则自动选择使用CCE的默认委托CCEAutoClusterAgency；当传空时，自动选择使用CCE的默认委托CCEAutoClusterAgency。
    
    [ > 关于CCE系统委托的说明详情参见[系统委托说明](https://support.huaweicloud.com/usermanual-cce/cce_10_0556.html)](tag:hws)
    [ > 关于CCE系统委托的说明详情参见[系统委托说明](https://support.huaweicloud.com/intl/zh-cn/usermanual-cce/cce_10_0556.html)](tag:hws_hk)
    
    **约束限制：**
    仅v1.28.15-r90、v1.29.15-r50、v1.30.14-r50、v1.31.14-r10、v1.32.9-r10、v1.33.7-r10、v1.34.3-r0及以上版本集群支持该参数
    **取值范围：**
    不涉及
    **默认取值：**
    空
  --spec.clusterUpgradeAction.isOnlyUpgrade
    optional    boolean    body    **参数解释：**
    是否在集群升级流程中跳过升级前检查。
    **约束限制：**
    不涉及
    **取值范围：**
    - false：表示在集群升级流程中会执行升级前检查。
    - true：表示在集群升级流程中跳过升级前检查。
    
    **默认取值：**
    false
  --spec.clusterUpgradeAction.nodeOrder.{*}.[N].nodeSelector.key
    optional    string    body    **参数解释：**
    标签键
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --spec.clusterUpgradeAction.nodeOrder.{*}.[N].nodeSelector.operator
    optional    string    body    **参数解释：**
    标签逻辑运算符
    **约束限制：**
    不涉及
    **取值范围：**
    - in：值在列表中
    - notin：值不在列表中
    - exists：标签存在
    - !：标签不存在
    - gt：大于
    - lt：小于
    
    **默认取值：**
    不涉及
  --spec.clusterUpgradeAction.nodeOrder.{*}.[N].nodeSelector.value.[N]
    optional    array<string>    body    **参数解释：**
    标签值。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --spec.clusterUpgradeAction.nodeOrder.{*}.[N].priority
    optional    integer    body    **参数解释：**
    该批次节点的优先级，数值越大优先级越高
    **约束限制：**
    不涉及
    **取值范围：**
    非负整数
    **默认取值：**
    0
  --spec.clusterUpgradeAction.nodePoolOrder.{*}
    optional    integer    body    **参数解释：**
    节点池升级顺序配置，key/value对格式。key表示节点池ID，默认节点池取值为"DefaultPool"，value表示对应节点池的优先级，默认值为0，优先级最低，数值越大优先级越高
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --spec.clusterUpgradeAction.strategy.inPlaceRollingUpdate.scope
    optional    string    body    **参数解释：**
    节点升级批次作用域
    **约束限制：**
    不涉及
    **取值范围：**
    - Cluster：节点升级批次配置应用到整个集群，整个升级过程不重置升级批次
    - NodePool：节点升级批次配置应用到节点池，升级每个节点池都会重置升级批次
    
    **默认取值：**
    Cluster
  --spec.clusterUpgradeAction.strategy.inPlaceRollingUpdate.userDefinedStep
    optional    integer    body    **参数解释：**
    每批升级的最大节点数量。升级时节点池之间会依次进行升级。节点池内的节点分批升级，第一批升级1个节点，第二批升级2个节点，后续每批升级节点数以2的幂数增加，直到达到您设置的每批最大升级节点数，并会持续作用在下一个节点池中
    **约束限制：**
    不涉及
    **取值范围：**
    [1-120]
    **默认取值：**
    不涉及
  --spec.clusterUpgradeAction.strategy.type
    optional    string    body    **参数解释：**
    升级策略类型
    **约束限制：**
    当前仅支持inPlaceRollingUpdate类型
    **取值范围：**
    - "inPlaceRollingUpdate"：原地升级类型
    
    **默认取值：**
    不涉及
  --spec.clusterUpgradeAction.targetVersion
    optional    string    body    **参数解释：**
    升级的目标集群版本，例如"v1.23"
    **约束限制：**
    只能升级到高版本，不允许填写等于或低于当前集群版本的值
    **取值范围：**
    CCE支持的集群版本
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud CCE UpgradeAutopilotCluster/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCE UpgradeAutopilotCluster/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "metadata": {
      "apiVersion": "value",
      "kind": "value"
    },
    "spec": {
      "clusterUpgradeAction": {
        "addons": [
          {
            "addonTemplateName": "value",
            "operation": "value",
            "values": "value",
            "version": "value"
          }
        ],
        "agencyName": "value",
        "isOnlyUpgrade": true,
        "nodeOrder": {
          "{*}": [
            {
              "nodeSelector": {
                "key": "value",
                "operator": "value",
                "value": [
                  {}
                ]
              },
              "priority": 1
            }
          ]
        },
        "nodePoolOrder": {
          "{*}": 1
        },
        "strategy": {
          "inPlaceRollingUpdate": {
            "scope": "value",
            "userDefinedStep": 1
          },
          "type": "value"
        },
        "targetVersion": "value"
      }
    }
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CCE UpgradeAutopilotCluster/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  metadata.uid
    string    **参数解释：**
    升级任务ID，可通过调用获取集群升级任务详情API查询进展
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  spec.clusterUpgradeAction.version
    string    **参数解释：**
    当前集群版本
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  spec.clusterUpgradeAction.targetVersion
    string    **参数解释：**
    目标集群版本，例如"v1.23"
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  spec.clusterUpgradeAction.targetPlatformVersion
    string    **参数解释：**
    目标集群的平台版本号，表示集群版本(version)下的内部版本，不支持用户指定。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  spec.clusterUpgradeAction.strategy.type
    string    **参数解释：**
    升级策略类型
    **约束限制：**
    当前仅支持inPlaceRollingUpdate类型
    **取值范围：**
    - "inPlaceRollingUpdate"：原地升级类型
    
    **默认取值：**
    不涉及
  spec.clusterUpgradeAction.strategy.inPlaceRollingUpdate.userDefinedStep
    integer    **参数解释：**
    每批升级的最大节点数量。升级时节点池之间会依次进行升级。节点池内的节点分批升级，第一批升级1个节点，第二批升级2个节点，后续每批升级节点数以2的幂数增加，直到达到您设置的每批最大升级节点数，并会持续作用在下一个节点池中
    **约束限制：**
    不涉及
    **取值范围：**
    [1-120]
    **默认取值：**
    不涉及
  spec.clusterUpgradeAction.strategy.inPlaceRollingUpdate.scope
    string    **参数解释：**
    节点升级批次作用域
    **约束限制：**
    不涉及
    **取值范围：**
    - Cluster：节点升级批次配置应用到整个集群，整个升级过程不重置升级批次
    - NodePool：节点升级批次配置应用到节点池，升级每个节点池都会重置升级批次
    
    **默认取值：**
    Cluster
  spec.clusterUpgradeAction.config
    object    **参数解释：**
    升级过程中指定的集群配置
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "metadata": {
    "uid": "976a33e2-f545-11ed-87af-0255ac1002c2"
  },
  "spec": {
    "clusterUpgradeAction": {
      "config": {},
      "strategy": {
        "inPlaceRollingUpdate": {
          "userDefinedStep": 20
        },
        "type": "inPlaceRollingUpdate"
      },
      "targetPlatformVersion": "cce.10",
      "targetVersion": "v1.23.8-r0",
      "version": "v1.19.16-r20"
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
