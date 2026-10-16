# ShowMultiCloudClusterAuth

获取多云集群的账号权限。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/container/kubernetes/multi-cloud/clusters/{{cluster_id}}/permissions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群id
    **约束限制**：
    不涉及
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
  --limit
    optional    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    不涉及
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    optional    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    默认为0
```

## 请求示例

1. 执行 `hcloud HSS ShowMultiCloudClusterAuth --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ShowMultiCloudClusterAuth --skeleton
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
hcloud HSS ShowMultiCloudClusterAuth --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**：
    账号总数
    **取值范围**：
    0-100
  data_list.[N].api_groups
    string    **参数解释**：
    API组
    **取值范围**：
    字符长度1-64位
  data_list.[N].resources
    string    **参数解释**：
    资源
    **取值范围**：
    字符长度1-16位
  data_list.[N].function
    string    **参数解释**：
    所属特性
    **取值范围**：
    字符长度1-16位
  data_list.[N].is_authed
    boolean    是否有权访问
  data_list.[N].advice
    string    **参数解释**：
    修复建议
    **取值范围**：
    字符长度1-128位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "advice": "请查阅资料中“配置kubeconfig文件”章节，配置对应的Rbac权限",
      "api_groups": "group1",
      "function": "资产管理",
      "is_authed": false,
      "resources": "namespaces"
    },
    {
      "advice": "请查阅资料中“配置kubeconfig文件”章节，配置对应的Rbac权限",
      "api_groups": "group2",
      "function": "容器安全响应",
      "is_authed": false,
      "resources": "pods/status"
    }
  ],
  "total_num": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
