# ListCceClusterDetectRisk

批量获取容器集群风险信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/container/kubernetes/clusters/risks/query`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
  --cluster_id_list.[N]
    required    array<string>    body    集群id列表
  --detect_type
    optional    string    body    查询类型，包含如下:
        - image : 镜像风险
        - baseline : 基线风险
        - vul : 漏洞风险
        - event : 入侵风险
```

## 请求示例

1. 执行 `hcloud HSS ListCceClusterDetectRisk --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListCceClusterDetectRisk --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cluster_id_list": [
      {}
    ],
    "detect_type": "value"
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
hcloud HSS ListCceClusterDetectRisk --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    集群总数
  data_list.[N].images_num
    integer    有风险镜像数量
  data_list.[N].baseline_risk_num
    integer    基线检查风险项总和
  data_list.[N].vul_num
    integer    漏洞数量
  data_list.[N].event_num
    integer    告警数量
  data_list.[N].protect_node_num
    integer    集群开启防护节点数量
  data_list.[N].node_total_num
    integer    集群节点总数
  data_list.[N].cluster_id
    string    集群id
  data_list.[N].charging_mode
    string    付费模式包括：
    - on_demand：按需
    - free：免费
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "baseline_risk_num": 1015,
      "charging_mode": "free",
      "cluster_id": "bXXb-d21a-499a-9006-6240XXXX4402",
      "event_num": 1000,
      "images_num": 10,
      "node_total_num": 50,
      "protect_node_num": 25,
      "vul_num": 15
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
