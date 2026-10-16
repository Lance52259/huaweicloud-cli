# AddCceIntegrationProtection

新建cce集成防护配置。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/container/kubernetes/clusters/protection-enable`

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
  --cce_protection_type
    required    string    body    **参数解释**:
    cce防护类型，
    **约束限制**:
    当前只支持集群级别防护
    **取值范围**:
    包含如下两种：
    - cluster_level：集群级别防护。
    - node_level：节点级别防护。
    **默认取值**:
    不涉及
  --charging_mode
    required    string    body    **参数解释**:
    付费模式
    **约束限制**:
    不涉及
    **取值范围**:
    包含如下两种：
    - on_demand：按需。
    - free_security_check：免费安全体检。
    **默认取值**:
    不涉及
  --cluster_name
    required    string    body    集群名称
  --cluster_type
    required    string    body    **参数解释**:
    cce集群类型
    **约束限制**:
    不涉及
    **取值范围**:
    包含如下两种：
    - existing：存量集群。
    - adding：新增集群。
    **默认取值**:
    不涉及
  --cluster_id
    optional    string    body    **参数解释**:
    集群id
    **约束限制**:
    新增集群没有集群id，存量集群的集群id必填
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    不涉及
  --prefer_packet_cycle
    optional    boolean    body    优先使用包周期配额；默认false
```

## 请求示例

1. 执行 `hcloud HSS AddCceIntegrationProtection --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS AddCceIntegrationProtection --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cce_protection_type": "value",
    "charging_mode": "value",
    "cluster_id": "value",
    "cluster_name": "value",
    "cluster_type": "value",
    "prefer_packet_cycle": true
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
hcloud HSS AddCceIntegrationProtection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
