# ListIacFileRiskPaths

获取iac文件风险路径列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/container/iac/file/risk/paths`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --file_id
    required    string    query    **参数解释**:
    文件ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64
    
    **默认取值**:
    不涉及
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
  --rule_id
    required    string    query    **参数解释**:
    风险检测规则ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64
    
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
  --namespace
    optional    string    query    资源所属的命名空间
  --resource_name
    optional    string    query    资源名称
  --resource_type
    optional    string    query    资源类型
```

## 请求示例

1. 执行 `hcloud HSS ListIacFileRiskPaths --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListIacFileRiskPaths --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "file_id": "value",
    "limit": 1,
    "namespace": "value",
    "offset": 1,
    "resource_name": "value",
    "resource_type": "value",
    "rule_id": "value"
  }
}
```

```bash
hcloud HSS ListIacFileRiskPaths --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    文件风险路径数量
  data_list.[N].resource_name
    string    资源名称
  data_list.[N].resource_type
    string    资源类型
  data_list.[N].namespace
    string    资源所属的命名空间
  data_list.[N].hit_rule
    string    风险命中的规则
  data_list.[N].hit_path
    string    存在风险的路径
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "hit_path": "spec.containers[0].command[1]",
      "hit_rule": "The API server container gphtest has insecure-port flag enabled",
      "namespace": "kube-system",
      "resource_name": "kube-apiserver-ecs-gph-k8s-master",
      "resource_type": "Pod"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
