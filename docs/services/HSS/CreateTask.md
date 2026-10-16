# CreateTask

创建任务。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/common/task`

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
  --task_type
    required    string    body    任务类型，包含如下
      - cluster_scan：集群扫描
      - iac_scan：iac扫描
  --cluster_scan_info.cluster_id_list.[N]
    optional    array<string>    body    集群id
  --cluster_scan_info.range_type
    optional    string    body    扫描范围类型，包含如下
      - all_cluster：扫描所有符合扫描条件的集群
      - specific_cluster: 扫描指定集群
  --cluster_scan_info.scan_type_list.[N]
    optional    array<string>    body    扫描项类型，包含如下
      - cluster_vul：集群漏洞
      - risk_assessment：风险评估
      - benchmark：安全合规
  --iac_scan_info.file_id_list.[N]
    optional    array<string>    body    文件id
  --iac_scan_info.file_type
    optional    string    body    文件类型，包含如下
      - dockerfile：Dockerfile文件
      - k8s_yaml：k8s yaml文件
```

## 请求示例

1. 执行 `hcloud HSS CreateTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS CreateTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cluster_scan_info": {
      "cluster_id_list": [
        {}
      ],
      "range_type": "value",
      "scan_type_list": [
        {}
      ]
    },
    "iac_scan_info": {
      "file_id_list": [
        {}
      ],
      "file_type": "value"
    },
    "task_type": "value"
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
hcloud HSS CreateTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    本次创建任务的id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "d8xxxx05-8xx5-4xx0-9xx6-c3dbxxxxxxac"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
