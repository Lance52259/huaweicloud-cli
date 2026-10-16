# AssociatePolicyGroup

为已经开启旗舰版或容器版防护的服务器部署策略组。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/policy/deploy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    optional    string    header    **参数解释**:
    区域ID，用于查询目的区域内的资产。获取方式请参见[获取区域ID](hss_02_0026.xml)。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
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
  --target_policy_group_id
    required    string    body    **参数解释**:
    部署的目标策略组ID
    **约束限制**:
    需查询ListPolicyGroup接口，仅支持传其返回参数data_list中support_version等于hss.version.premium或hss.version.container.enterprise的group_id
    **取值范围**:
    只能由英文字母、数字及“-”组成，字符长度36-64位
    **默认取值**:
    不涉及
  --deploy_type
    optional    string    body    **参数解释**:
    需要部署策略组的实例类型（预留字段）
    **约束限制**:
    不涉及
    **取值范围**:
    - host: 主机。
    - pod: pod实例。
    - workload: 工作负载。
    - cluster: 集群。
    
    **默认取值**:
    host
  --host_id_list.[N]
    optional    array<string>    body    **参数解释**:
    需要部署策略组的已开启旗舰版或容器版防护的主机/pod实例/负载/集群ID列表
    **约束限制**:
    需查询ListHostStatus接口，仅支持传其返回参数data_list中version等于hss.version.premium或hss.version.container.enterprise的host_id
    **取值范围**:
    最少0条，最多10000条
    **默认取值**:
    不涉及
  --operate_all
    optional    boolean    body    **参数解释**:
    是否要对全量主机/pod实例/工作负载/集群部署策略。
    **约束限制**:
    不涉及
    **取值范围**:
    - true: 自动筛选符合策略组支持版本和操作系统版本的全量主机/pod实例/工作负载/集群部署策略，不需填写host_id_list。
    - false: 非全量部署，仅对指定的主机/pod实例/工作负载/集群部署策略，需要填写host_id_list。
    
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS AssociatePolicyGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS AssociatePolicyGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "deploy_type": "value",
    "host_id_list": [
      {}
    ],
    "operate_all": true,
    "target_policy_group_id": "value"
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
hcloud HSS AssociatePolicyGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
