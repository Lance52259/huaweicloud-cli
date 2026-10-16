# ListSecurityGroupPolicies

查询云原生网络模式2.0的集群已配置的安全组策略。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/container-network/{{cluster_id}}/security-group-policies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群id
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

1. 执行 `hcloud HSS ListSecurityGroupPolicies --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListSecurityGroupPolicies --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud HSS ListSecurityGroupPolicies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    总共记录数
  data_list.[N].policy_id
    string    策略Id
  data_list.[N].policy_name
    string    策略名称
  data_list.[N].pod_selector
    string    选择器
  data_list.[N].security_groups.[N].security_group_id
    string    **参数解释**
    云原生网络模型中安全组的唯一标识，用于关联具体安全组到策略
    **约束限制**
    安全组需与集群处于同一VPC网络，否则关联失败
    **取值范围**
    字符长度1-64位，支持字母、数字、短横线（-）、下划线（_）
    **默认取值**
    无
  data_list.[N].security_groups.[N].security_group_name
    string    **参数解释**
    安全组的名称，用于辅助标识安全组，仅作展示用途
    **约束限制**
    若传入该参数，需与security_group_id对应的安全组名称一致，否则可能导致展示异常（不影响功能）
    **取值范围**
    字符长度1-64位，支持中文、英文、数字、短横线（-）、下划线（_）
    **默认取值**
    无，默认使用安全组ID对应的系统名称
  data_list.[N].security_groups.[N].security_group_description
    string    **参数解释**
    安全组的描述信息，用于记录安全组的用途、权限范围等备注
    **约束限制**
    描述内容不能包含HTML标签等特殊字符
    **取值范围**
    字符长度0-256位，支持中文、英文、数字、常用标点符号及空格
    **默认取值**
    无，不修改安全组描述（若原有描述为空则保持为空）
  data_list.[N].workload_id
    string    工作负载ID
  data_list.[N].workload_name
    string    工作负载名称
  data_list.[N].workload_type
    string    **参数解释**:
    工作负载类型
    **取值范围**:
    - deployments：无状态负载
    - statefulsets：有状态负载
    - daemonsets：守护进程表
  data_list.[N].namespace_id
    string    命名空间id
  data_list.[N].namespace
    string    命名空间
  data_list.[N].create_time
    string    创建时间
  data_list.[N].policy_content
    string    策略yaml格式内容
  last_update_time
    integer    数据最近同步时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "create_time": "1710332874658",
      "namespace": "monitoring",
      "namespace_id": "dd12895a-fda4-45fb-815f-044f410f75de",
      "pod_selector": "{\"app\":\"log-agent-log-operator\",\"release\":\"cceaddon-log-agent\"}",
      "policy_content": "{\"apiVersion\":\"crd.yangtse.cni/v1\",\"kind\":\"SecurityGroup\",\"metadata\":{\"generation\":1,\"finalizers\":[\"yangtse.io/security-group-cleanup\"],\"uid\":\"07ffd721-1a1a-4e0a-9479-11e72f5049b0\",\"managedFields\":[{\"apiVersion\":\"crd.yangtse.cni/v1\",\"fieldsV1\":{\"f:metadata\":{\"f:labels\":{\"f:app\":{},\".\":{}}},\"f:spec\":{\"f:podSelector\":{\"f:matchLabels\":{\"f:app\":{},\"f:release\":{},\".\":{}},\".\":{}},\"f:securityGroups\":{},\".\":{}}},\"manager\":\"cfe-apiserver\",\"time\":\"2024-03-08T09:23:43Z\",\"operation\":\"Update\",\"fieldsType\":\"FieldsV1\"},{\"apiVersion\":\"crd.yangtse.cni/v1\",\"fieldsV1\":{\"f:metadata\":{\"f:finalizers\":{\"v:\\\"yangtse.io/security-group-cleanup\\\"\":{},\".\":{}}}},\"manager\":\"controller\",\"time\":\"2024-03-08T09:23:43Z\",\"operation\":\"Update\",\"fieldsType\":\"FieldsV1\"}],\"resourceVersion\":\"10362662\",\"creationTimestamp\":\"2024-03-08T09:23:43Z\",\"name\":\"glz-test\",\"namespace\":\"monitoring\",\"labels\":{\"app\":\"log-agent-log-operator\"}},\"spec\":{\"podSelector\":{\"matchLabels\":{\"app\":\"log-agent-log-operator\",\"release\":\"cceaddon-log-agent\"}},\"securityGroups\":[{\"id\":\"6daf50f9-88d8-44f8-84d2-4426b255315a\"}]}}",
      "policy_id": "07ffd721-1a1a-4e0a-9479-11e72f5049b0",
      "policy_name": "gz-test",
      "security_groups": [
        {
          "security_group_description": "测试用安全组",
          "security_group_id": "6daf50f9-88d8-44f8-84d2-4426b255314a",
          "security_group_name": "gz-test"
        }
      ],
      "workload_id": "3d30ed8a-5534-4b41-9977-dbd83aa22b34",
      "workload_name": "log-agent-log-operato",
      "workload_type": "deployments"
    }
  ],
  "last_update_time": 1743644574000,
  "total_num": 20
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
