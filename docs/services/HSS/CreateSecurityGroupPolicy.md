# CreateSecurityGroupPolicy

创建安全组策略(云原生网络模型)。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/container-network/{{cluster_id}}/{{namespace}}/security-group-policy`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群id
  --namespace
    required    string    path    命名空间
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
  --policy_name
    required    string    body    策略名称
  --security_groups.[N].security_group_id
    required    string    body    **参数解释**
    云原生网络模型中安全组的唯一标识，用于关联具体安全组到策略
    **约束限制**
    安全组需与集群处于同一VPC网络，否则关联失败
    **取值范围**
    字符长度1-64位，支持字母、数字、短横线（-）、下划线（_）
    **默认取值**
    无
  --workload_id
    required    string    body    工作负载ID
  --workload_name
    required    string    body    工作负载名称
  --workload_type
    required    string    body    **参数解释**:
    工作负载类型
    **取值范围**:
    - deployments：无状态负载
    - statefulsets：有状态负载
    - daemonsets：守护进程表
  --security_groups.[N].security_group_description
    optional    string    body    **参数解释**
    安全组的描述信息，用于记录安全组的用途、权限范围等备注
    **约束限制**
    描述内容不能包含HTML标签等特殊字符
    **取值范围**
    字符长度0-256位，支持中文、英文、数字、常用标点符号及空格
    **默认取值**
    无，不修改安全组描述（若原有描述为空则保持为空）
  --security_groups.[N].security_group_name
    optional    string    body    **参数解释**
    安全组的名称，用于辅助标识安全组，仅作展示用途
    **约束限制**
    若传入该参数，需与security_group_id对应的安全组名称一致，否则可能导致展示异常（不影响功能）
    **取值范围**
    字符长度1-64位，支持中文、英文、数字、短横线（-）、下划线（_）
    **默认取值**
    无，默认使用安全组ID对应的系统名称
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS CreateSecurityGroupPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS CreateSecurityGroupPolicy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "policy_name": "glz-test",
    "security_groups": [
      {
        "security_group_description": "测试用安全组",
        "security_group_id": "6daf50f9-88d8-44f8-84d2-4426b255314a",
        "security_group_name": "gz-test"
      }
    ],
    "workload_id": "3d30ed8a-5534-4b40-9977-dbd83aa22b35",
    "workload_name": "log-agent-log-operator",
    "workload_type": "deployments"
  },
  "path": {
    "cluster_id": "value",
    "namespace": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS CreateSecurityGroupPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
