# ListClusterProtectionPolicyDetail

查看指定策略的详情。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/cluster-protect/policy/{{policy_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --policy_id
    required    string    path    **参数解释**：
    策略ID
    **约束限制**：
    必填
    **取值范围**：
    字符长度1-64位
    **默认取值**：
    不涉及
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

```bash
hcloud HSS ListClusterProtectionPolicyDetail --cli-profile=profileName --project_id=value --policy_id=value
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
      "cluster_id": "149dab20-2ebb-4925-8ca8-6bfd511a8f01",
      "cluster_name": "test-lby",
      "content": {
        "action": 0,
        "enable_image_startup": false,
        "policy_type": "baselines",
        "risky_item": [
          "1.1",
          "1.10",
          "1.11",
          "1.12",
          "1.13",
          "1.14",
          "1.15",
          "1.16",
          "1.17",
          "1.2",
          "1.3",
          "1.4",
          "1.5",
          "1.6",
          "1.7",
          "1.8",
          "1.9"
        ],
        "severity": 4
      },
      "description": "testK8s",
      "image_num": 10,
      "labels_num": 0,
      "policy_id": "042a0ffd-6883-4ea6-be28-9e20ff83cb10",
      "policy_name": "默认模板",
      "resources": [
        {
          "cluster_id": "149dab20-2ebb-4925-8ca8-6bfd511a8f01",
          "cluster_name": "test-lby",
          "images": [
            "anp-agent"
          ],
          "labels": []
        }
      ],
      "status": "inuse",
      "template_id": "",
      "white_images": []
    }
  ],
  "enterprise_project_id": "0",
  "project_id": "84bxxx",
  "total_num": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
