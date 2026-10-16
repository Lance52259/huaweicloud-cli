# ListCceClusterConfig

获取集群配置。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/container/kubernetes/clusters/configs/batch-query`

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
  --cluster_info_list.[N].cluster_id
    required    string    body    集群id
  --cluster_info_list.[N].cluster_name
    required    string    body    集群名称
  --cluster_id_list.[N]
    optional    array<string>    body    集群id列表
```

## 请求示例

1. 执行 `hcloud HSS ListCceClusterConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListCceClusterConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cluster_id_list": [
      {}
    ],
    "cluster_info_list": [
      {
        "cluster_id": "value",
        "cluster_name": "value"
      }
    ]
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
hcloud HSS ListCceClusterConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    配置总数
  data_list.[N].cluster_id
    string    集群id
  data_list.[N].protect_node_num
    integer    集群开启防护节点数量
  data_list.[N].protect_interrupt_node_num
    integer    集群防护中断节点数量
  data_list.[N].protect_degradation_node_num
    integer    集群防护降级节点数量
  data_list.[N].unprotect_node_num
    integer    集群防护中断节点数量
  data_list.[N].node_total_num
    integer    集群节点总数
  data_list.[N].cluster_name
    string    集群名称
  data_list.[N].charging_mode
    string    **参数解释**:
    付费模式
    **取值范围**:
    包含以下两种：
    - on_demand：按需。
    - free：免费。
  data_list.[N].prefer_packet_cycle
    integer    优先使用包周期配额；默认0
  data_list.[N].protect_type
    string    **参数解释**:
    cce集群防护类型
    **取值范围**:
    - cluster_level：集群级别。
    - node_level：节点级别。
  data_list.[N].protect_status
    string    **参数解释**:
    防护状态
    **取值范围**:
    - protecting：防护中。
    - part_protect：部分防护。
    - creating：开启中。
    - error_protect：防护异常。
    - unprotect：未防护。
    - wait_protect：待防护。
  data_list.[N].cluster_type
    string    **参数解释**:
    集群类型
    **取值范围**:
    - existing：存量集群。
    - adding：新增集群。
  data_list.[N].fail_reason
    string    fail reason
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "cluster_id": "6a321faa6e6c4a18b5bf19dd9543test",
      "protect_status": "unprotect"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
