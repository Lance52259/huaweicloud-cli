# CreateClusterProtectionPolicy

新建集群防护策略。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/cluster-protect/policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
  --content.action
    required    integer    body    防护动作
      - 0: 告警
      - 1: 阻断
      - 2: 放行
  --content.enable_image_startup
    required    boolean    body    是否允许未扫描镜像启动
  --content.policy_type
    required    string    body    告警策略:
    - vuls: 漏洞
    - baselines: 基线 
    - malwares: 恶意脚本
  --content.risky_item.[N]
    required    array<string>    body    危险项Id
  --content.severity
    required    integer    body    风险等级
  --parameters
    required    string    body    策略参数值
  --policy_description
    required    string    body    策略描述
  --policy_id
    required    string    body    策略ID
  --policy_name
    required    string    body    策略名称
  --resources.[N].cluster_id
    required    string    body    集群id
  --resources.[N].cluster_name
    required    string    body    集群名称
  --resources.[N].images.[N]
    required    array<string>    body    镜像名
  --resources.[N].labels.[N]
    required    array<string>    body    label
  --resources.[N].namespaces.[N]
    required    array<string>    body    namespace
  --template_id
    required    string    body    模板ID
  --white_image_list.[N].cluster_id
    required    string    body    **参数解释**：
    集群ID
    **取值范围**：
    不涉及
  --white_image_list.[N].image_name
    required    string    body    **参数解释**：
    镜像名称
    **取值范围**：
    不涉及
  --white_image_list.[N].image_version
    required    string    body    **参数解释**：
    镜像版本
    **取值范围**：
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS CreateClusterProtectionPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS CreateClusterProtectionPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "content": {
      "action": 1,
      "enable_image_startup": true,
      "policy_type": "value",
      "risky_item": [
        {}
      ],
      "severity": 1
    },
    "parameters": "value",
    "policy_description": "value",
    "policy_id": "value",
    "policy_name": "value",
    "resources": [
      {
        "cluster_id": "value",
        "cluster_name": "value",
        "images": [
          {}
        ],
        "labels": [
          {}
        ],
        "namespaces": [
          {}
        ]
      }
    ],
    "template_id": "value",
    "white_image_list": [
      {
        "cluster_id": "value",
        "image_name": "value",
        "image_version": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS CreateClusterProtectionPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
