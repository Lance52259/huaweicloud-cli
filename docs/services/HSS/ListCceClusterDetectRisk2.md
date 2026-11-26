# ListCceClusterDetectRisk2

批量获取容器集群风险信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/container/kubernetes/clusters/risks/query`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
    required    array<string>    body    **参数解释**：
    集群ID列表
    **约束限制**：
    不涉及
    **取值范围**：
    数组长度0-200，每个元素字符长度0-128位
    **默认取值**：
    不涉及
  --detect_type
    optional    string    body    **参数解释**：
    查询类型
    **约束限制**：
    不涉及
    **取值范围**：
    - image：镜像风险
    - baseline：基线风险
    - vul：漏洞风险
    - event：入侵风险
    
    **默认取值**：
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ListCceClusterDetectRisk2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListCceClusterDetectRisk2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cluster_id_list": [
      {}
    ],
    "detect_type": "vul"
  },
  "path": {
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
hcloud HSS ListCceClusterDetectRisk2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**：
    集群总数
    **取值范围**：
    0~200
  data_list.[N].images_num
    integer    **参数解释**：
    有风险镜像数量
    **取值范围**：
    0~2147483647
  data_list.[N].baseline_risk_num
    integer    **参数解释**：
    基线检查风险项总和
    **取值范围**：
    0~2147483647
  data_list.[N].vul_num
    integer    **参数解释**：
    漏洞数量
    **取值范围**：
    0~2147483647
  data_list.[N].event_num
    integer    **参数解释**：
    告警数量
    **取值范围**：
    0~2147483647
  data_list.[N].protect_node_num
    integer    **参数解释**：
    集群开启防护节点数量
    **取值范围**：
    0~2147483647
  data_list.[N].node_total_num
    integer    **参数解释**：
    集群节点总数
    **取值范围**：
    0~2147483647
  data_list.[N].cluster_id
    string    **参数解释**：
    集群ID
    **取值范围**：
    字符长度0-128位
  data_list.[N].charging_mode
    string    **参数解释**：
    付费模式
    **取值范围**：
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
