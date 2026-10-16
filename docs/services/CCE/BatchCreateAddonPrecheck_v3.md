# BatchCreateAddonPrecheck

该API用于在指定集群下批量创建插件检查任务。

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`POST /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/addons/precheck`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
  --apiVersion
    required    string    body    **参数解释：**
    API版本
    **约束限制：**
    该值不可修改
    **取值范围：**
    固定值"v3"
    **默认取值：**
    v3
  --kind
    required    string    body    **参数解释：**
    API类型
    **约束限制：**
    该值不可修改
    **取值范围：**
    固定值"AddonCheck"
    **默认取值：**
    AddonCheck
  --spec.addonList.[N].addonInstanceID
    required    string    body    **参数解释：**
    插件实例ID，可以通过[获取AddonInstance列表](cce_02_0326.xml)中的items[].metadata.uid字段获取
    **约束限制：**
    此参数必填
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --spec.addonList.[N].addonTemplateName
    required    string    body    **参数解释：**
    插件模板名称
    **约束限制：**
    不涉及
    **取值范围：**
    cce服务支持的插件模板
    **默认取值：**
    不涉及
  --spec.addonList.[N].type
    required    string    body    **参数解释：**
    插件检查类型
    **约束限制：**
    此参数必填。
    **取值范围：**
    - addonStatic: 运行中插件巡检
    - addonUpgrade: 插件升级前检查
    
    **默认取值：**
    不涉及
  --spec.clusterID
    required    string    body    **参数解释：**
    集群ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --spec.addonList.[N].targetVersion
    optional    string    body    **参数解释：**
    插件升级的目标版本
    **约束限制：**
    插件升级场景下，此参数必填。
    **取值范围：**
    cce服务提供的插件版本，可以通过[查询AddonTemplates列表](cce_02_0321.xml)中的items[].spec.versions.version字段获取
    **默认取值：**
    不涉及
  --spec.addonList.[N].values.{*}
    optional    object    body    **参数解释：**
    插件模板编辑/升级参数（各插件不同），请根据具体插件模板信息填写参数
    **约束限制：**
    不涉及
```

## 请求示例

1. 执行 `hcloud CCE BatchCreateAddonPrecheck/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCE BatchCreateAddonPrecheck/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "apiVersion": "value",
    "kind": "value",
    "spec": {
      "addonList": [
        {
          "addonInstanceID": "value",
          "addonTemplateName": "value",
          "targetVersion": "value",
          "type": "value",
          "values": {
            "{*}": "value"
          }
        }
      ],
      "clusterID": "value"
    }
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CCE BatchCreateAddonPrecheck/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  kind
    string    **参数解释：**
    API类型
    **约束限制：**
    该值不可修改
    **取值范围：**
    固定值"AddonCheck"
    **默认取值：**
    AddonCheck
  apiVersion
    string    **参数解释：**
    API版本
    **约束限制：**
    该值不可修改
    **取值范围：**
    固定值"v3"
    **默认取值：**
    v3
  spec.clusterID
    string    **参数解释：**
    集群ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  spec.addonList.[N].addonTemplateName
    string    **参数解释：**
    插件模板名称
    **约束限制：**
    不涉及
    **取值范围：**
    cce服务支持的插件模板
    **默认取值：**
    不涉及
  spec.addonList.[N].addonInstanceID
    string    **参数解释：**
    插件实例ID，可以通过[获取AddonInstance列表](cce_02_0326.xml)中的items[].metadata.uid字段获取
    **约束限制：**
    此参数必填
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  spec.addonList.[N].targetVersion
    string    **参数解释：**
    插件升级的目标版本
    **约束限制：**
    插件升级场景下，此参数必填。
    **取值范围：**
    cce服务提供的插件版本，可以通过[查询AddonTemplates列表](cce_02_0321.xml)中的items[].spec.versions.version字段获取
    **默认取值：**
    不涉及
  spec.addonList.[N].type
    string    **参数解释：**
    插件检查类型
    **约束限制：**
    此参数必填。
    **取值范围：**
    - addonStatic: 运行中插件巡检
    - addonUpgrade: 插件升级前检查
    
    **默认取值：**
    不涉及
  spec.addonList.[N].values.{*}
    object    **参数解释：**
    插件模板编辑/升级参数（各插件不同），请根据具体插件模板信息填写参数
    **约束限制：**
    不涉及
  status.items.[N].metadata.type
    string    **参数解释：**
    插件检查类型
    **取值范围：**
    - addonStatic: 运行中插件巡检
    - addonUpgrade: 插件升级前检查
  status.items.[N].metadata.taskID
    string    **参数解释：**
    插件检查任务ID，用于任务检查结果查询
    **取值范围：**
    不涉及
  status.items.[N].metadata.addonTemplateName
    string    **参数解释：**
    插件模板名称
    **取值范围：**
    cce服务提供的插件模板，可以通过[查询AddonTemplates列表](cce_02_0321.xml)中的items[].metadata.name字段获取
  status.items.[N].metadata.addonInstanceName
    string    **参数解释：**
    插件实例名称
    **取值范围：**
    不涉及
  status.items.[N].metadata.addonInstanceID
    string    **参数解释：**
    插件实例ID
    **取值范围：**
    不涉及
  status.items.[N].metadata.createTimeStamp
    string    **参数解释：**
    插件检查任务创建时间
    **取值范围：**
    不涉及
  status.items.[N].metadata.expireTimeStamp
    string    **参数解释：**
    插件检查任务超时时间，仅终态（Failed/Success）任务存在此字段
    **取值范围：**
    不涉及
  status.items.[N].spec.addonTargetVersion
    string    **参数解释：**
    插件升级目标版本
    **取值范围：**
    不涉及
  status.items.[N].status.status
    string    **参数解释：**
    插件检查状态
    **取值范围：**
    - Init: 插件检查状态，初始化
    - Running: 插件检查状态，检查中
    - Failed: 插件检查状态，检查完成有风险
    - Success: 插件检查状态，检查完成无风险
  status.items.[N].status.message
    string    **参数解释：**
    插件检查结果信息
    **取值范围：**
    不涉及
  status.items.[N].status.riskList.[N].riskName
    string    **参数解释：**
    风险项名称
    **取值范围：**
    不涉及
  status.items.[N].status.riskList.[N].level
    string    **参数解释：**
    风险等级
    **取值范围：**
    - Warning: 中危，允许跳过
    - Fatal: 高危，不允许跳过
  status.items.[N].status.riskList.[N].status
    string    **参数解释：**
    风险项检查状态
    **取值范围：**
    - Init: 风险项检查状态，初始化
    - Running: 风险项检查状态，检查中
    - Failed: 风险项检查状态，检查完成有风险
    - Success: 风险项检查状态，检查完成无风险
  status.items.[N].status.riskList.[N].message
    string    **参数解释：**
    风险检查结果说明
    **取值范围：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "apiVersion": "v3",
  "kind": "AddonCheck",
  "spec": {
    "addonList": [
      {
        "addonInstanceID": "8fcaa506-809d-4f33-91b3-b27efcbeb540",
        "addonTemplateName": "coredns",
        "type": "addonUpgrade",
        "values": {
          "basic": {
            "cluster_ip": "10.247.3.10",
            "image_version": "1.17.15",
            "platform": "linux-amd64",
            "rbac_enabled": true,
            "swr_addr": "",
            "swr_user": "hwofficial"
          },
          "custom": {
            "cluster_id": "8fcaa506-809d-4f33-91b3-b27efcbeb540",
            "stub_domains": {},
            "tenant_id": "0504201b6c80256b2f08c0099f0c8fe4",
            "upstream_nameservers": []
          },
          "flavor": {
            "name": 2500,
            "replicas": 2,
            "resources": [
              {
                "limitsCpu": "500m",
                "limitsMem": "512Mi",
                "name": "coredns",
                "requestsCpu": "500m",
                "requestsMem": "512Mi"
              }
            ]
          }
        }
      }
    ],
    "clusterID": "6b400e1c-4368-11f0-ba56-0255ac100037"
  },
  "status": {
    "items": [
      {
        "metadata": {
          "addonInstanceID": "8fcaa506-809d-4f33-91b3-b27efcbeb540",
          "addonInstanceName": "cceaddon-coredns",
          "addonTemplateName": "coredns",
          "createTimeStamp": "2025-08-13T11:24:37.312017086+08:00",
          "taskID": "22386048-d955-4409-bc71-20cc2b774245",
          "type": "addonUpgrade"
        },
        "spec": {
          "addonTargetVersion": "1.27.1"
        },
        "status": {
          "riskList": [
            {
              "level": "Warning",
              "riskName": "K8sResourceModified",
              "status": "Init"
            },
            {
              "level": "Warning",
              "riskName": "AddonValidate",
              "status": "Init"
            },
            {
              "level": "Warning",
              "riskName": "AddonStatus",
              "status": "Init"
            }
          ],
          "status": "Init"
        }
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
