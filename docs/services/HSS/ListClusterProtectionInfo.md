# ListClusterProtectionInfo

查询集群防护信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/cluster-protect/clusters`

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
hcloud HSS ListClusterProtectionInfo --cli-profile=profileName --project_id=value --limit=1 --offset=1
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
  data_list.[N].cluster_name
    string    **参数解释**：
    集群名称
    **取值范围**：
    不涉及
  data_list.[N].cluster_id
    string    **参数解释**：
    集群ID
    **取值范围**：
    不涉及
  data_list.[N].cluster_version
    string    **参数解释**：
    集群版本
    **取值范围**：
    不涉及
  data_list.[N].protect_status
    string    **参数解释**：
    白名单规则类型
    **取值范围**:
    - unprotected：未保护。
    - plugin error：插件错误。
    - protected with policy：受策略保护。
    - deploy policy failed：部署策略失败。
    - protected without policy：无策略保护。
    - uninstall failed：卸载失败。
    - uninstall：卸载。
  data_list.[N].policy_num
    integer    **参数解释**：
    策略数量
    **取值范围**：
    不涉及
  data_list.[N].cluster_status
    string    **参数解释**：
    集群运行状态
    **取值范围**:
    - Available：可用。
    - Unavailable：不可用。
  data_list.[N].cluster_type
    string    **参数解释**：
    集群类型
    **取值范围**:
    - k8s：原生集群。
    - cce：CCE集群。
    - ali：阿里云集群。
    - tencent：腾讯云集群。
    - azure：微软云集群。
    - aws：亚马逊集群。
    - self_built_hw：华为云自建集群。
    - self_built_idc：IDC自建集群。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "cluster_id": "05677f29-1ab0-4ea0-91a3-a72cb8bae59c",
      "cluster_name": "dfx-master",
      "cluster_status": "Available",
      "cluster_type": "self_built_idc",
      "policy_num": 0,
      "protect_status": "unprotected"
    }
  ],
  "total_num": 14
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
