# ListClusterProtectionPolicy

获取集群防护策略列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/cluster-protect/policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    必填
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    required    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    不涉及
  --cluster_id
    optional    string    query    集群ID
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
```

## 请求示例

1. 执行 `hcloud HSS ListClusterProtectionPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListClusterProtectionPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_id": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud HSS ListClusterProtectionPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    总数
    **取值范围**:
    最小值0，最大值10000
  x_auth_token
    string    **参数解释**:
    用户Token
    **取值范围**:
    字符长度1-32768位
  project_id
    string    **参数解释**:
    项目ID
    **取值范围**:
    字符长度1-32768位
  enterprise_project_id
    string    **参数解释**:
    主机所属的企业项目ID
    **取值范围**:
    字符长度1-256位
  region
    string    **参数解释**:
    Region ID
    **取值范围**:
    字符长度1-32768位
  general_policy_num
    integer    **参数解释**:
    通用策略数
    **取值范围**:
    最小值0，最大值2147483647
  malicious_image_policy_num
    integer    **参数解释**:
    恶意镜像策略数
    **取值范围**:
    最小值0，最大值2147483647
  security_policy_num
    integer    **参数解释**:
    安全镜像策略数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].cluster_id
    string    **参数解释**：
    集群ID
    **取值范围**：
    不涉及
  data_list.[N].cluster_name
    string    **参数解释**：
    集群名称
    **取值范围**：
    不涉及
  data_list.[N].content
    object    **参数解释**：
    策略内容
    **取值范围**：
    不涉及
  data_list.[N].deploy_content
    string    **参数解释**：
    部署内容
    **取值范围**：
    不涉及
  data_list.[N].parameters
    string    **参数解释**：
    参数
    **取值范围**：
    不涉及
  data_list.[N].policy_name
    string    **参数解释**：
    策略名称
    **取值范围**：
    不涉及
  data_list.[N].policy_id
    string    **参数解释**：
    策略ID
    **取值范围**：
    不涉及
  data_list.[N].resources.[N].cluster_id
    string    **参数解释**：
    集群id
    **取值范围**：
    不涉及
  data_list.[N].resources.[N].cluster_name
    string    **参数解释**：
    集群名称
    **取值范围**：
    不涉及
  data_list.[N].resources.[N].images.[N]
    array<string>    **参数解释**：
    镜像
    **取值范围**：
    不涉及
  data_list.[N].resources.[N].labels.[N]
    array<string>    **参数解释**：
    标签
    **取值范围**：
    不涉及
  data_list.[N].resources.[N].namespace
    string    **参数解释**：
    命名空间
    **取值范围**：
    不涉及
  data_list.[N].template_id
    string    **参数解释**：
    模板ID
    **取值范围**：
    不涉及
  data_list.[N].template_name
    string    **参数解释**：
    模板名称
    **取值范围**：
    不涉及
  data_list.[N].template_type
    string    **参数解释**：
    模板类型
    **取值范围**：
    不涉及
  data_list.[N].description
    string    **参数解释**：
    策略描述
    **取值范围**：
    不涉及
  data_list.[N].update_time
    integer    **参数解释**：
    更新时间
    **取值范围**：
    不涉及
  data_list.[N].create_time
    integer    **参数解释**：
    创建时间
    **取值范围**：
    不涉及
  data_list.[N].image_num
    integer    **参数解释**：
    防护镜像数量
    **取值范围**：
    不涉及
  data_list.[N].labels_num
    integer    **参数解释**：
    防护标签数量
    **取值范围**：
    不涉及
  data_list.[N].status
    string    **参数解释**：
    状态
    **取值范围**：
    不涉及
  data_list.[N].white_images.[N].cluster_id
    string    **参数解释**：
    集群ID
    **取值范围**：
    不涉及
  data_list.[N].white_images.[N].image_name
    string    **参数解释**：
    镜像名称
    **取值范围**：
    不涉及
  data_list.[N].white_images.[N].image_version
    string    **参数解释**：
    镜像版本
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "cluster_id": "a4fda1ec-8af2-11f1-b224-0255ac100b0f",
      "cluster_name": "buyaodong-rasptest-0729",
      "content": {
        "action": 1,
        "enable_image_startup": false,
        "policy_type": "vuls",
        "risky_item": [],
        "severity": 7
      },
      "deploy_content": "{\"apiVersion\":\"constraints.gatekeeper.sh/v1beta1\",\"kind\":\"K8sMaliciousImagePrevent\",\"metadata\":{\"name\":\"k8smaliciousimageprevent-c0a9c9\"},\"spec\":{\"enforcementAction\":\"deny\",\"match\":{\"kinds\":[{\"apiGroups\":[\"apps\"],\"kinds\":[\"Deployment\"]},{\"apiGroups\":[\"\"],\"kinds\":[\"Pod\"]}],\"namespaceSelector\":{\"matchExpressions\":[{\"key\":\"kubernetes.io/metadata.name\",\"operator\":\"In\",\"values\":[\"default\"]}]}},\"parameters\":{\"images\":[\"tomcat_rasp:vulns\",\"tomcat_rasp:8-1.4.1\",\"tomcat_rasp:9-1.4.1\"],\"labels\":[],\"policyType\":\"vuls\",\"riskyItem\":[],\"severity\":7,\"unscanned\":\"false\"}}}",
      "description": "K8sMaliciousImagePrevent20260806154148559",
      "image_num": 3,
      "labels_num": 0,
      "policy_id": "fe57ef4b-69db-41f8-9e25-881a8ac0a9c9",
      "policy_name": "K8sMaliciousImagePrevent20260806154148559",
      "resources": [
        {
          "cluster_id": "a4fda1ec-8af2-11f1-b224-0255ac100b0f",
          "cluster_name": "buyaodong-rasptest-0729",
          "images": [
            "tomcat_rasp:vulns",
            "tomcat_rasp:8-1.4.1",
            "tomcat_rasp:9-1.4.1"
          ],
          "labels": [],
          "namespace": "default"
        }
      ],
      "status": "inuse",
      "template_id": "f88c312e-17dc-4940-8887-b430092defau",
      "template_name": "K8sMaliciousImagePrevent",
      "template_type": "maliciousImage",
      "white_images": [
        {
          "image_name": "nginx",
          "image_version": "v1"
        }
      ]
    }
  ],
  "enterprise_project_id": "0",
  "general_policy_num": 0,
  "malicious_image_policy_num": 1,
  "project_id": "",
  "security_policy_num": 0,
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
