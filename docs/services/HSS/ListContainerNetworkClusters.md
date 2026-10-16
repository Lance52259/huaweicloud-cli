# ListContainerNetworkClusters

查询容器防护的集群信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/container-network/cluster`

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
hcloud HSS ListContainerNetworkClusters --cli-profile=profileName --project_id=value --limit=1 --offset=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    总数
  data_list.[N].cluster_id
    string    集群ID
  data_list.[N].cluster_name
    string    集群名称
  data_list.[N].cluster_type
    string    集群类型:
      - cce：cce集群
      - k8s：k8s集群 
      - ali：阿里云集群
      - tencent：腾讯云集群
      - azure：微软云集群
      - aws：亚马逊集群
      - self_built_hw：华为云自建集群
      - self_built_idc：IDC自建集群
  data_list.[N].version
    string    集群版本
  data_list.[N].mode
    string    网络模型:
      - overlay_l2：容器隧道网络
      - vpc-router：VPC网络
      - eni：云原生网络2.0
      - native-network：K8S原生网络
  data_list.[N].namespace_num
    integer    命名空间数
  data_list.[N].policy_num
    integer    策略数量
  data_list.[N].protection_status
    boolean    **参数解释**:
    防护状态
    **取值范围**:
    - true: 防护中
    - false: 未防护
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "cluster_id": "b075094b-d21a-499a-9006-624089c94402",
      "cluster_name": "ywk-55555",
      "cluster_type": "self_built_hw",
      "mode": "native-network",
      "namespace_num": 0,
      "policy_num": 0,
      "protection_status": true
    },
    {
      "cluster_id": "3af2ba4f-1c1d-11ef-935c-0255ac100b0f",
      "cluster_name": "cce-hss-jwmtest",
      "cluster_type": "cce",
      "mode": "eni",
      "namespace_num": 0,
      "policy_num": 0,
      "protection_status": true,
      "version": "v1.29"
    }
  ],
  "total_num": 13
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
