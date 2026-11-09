# ListTaskResources

查询当前任务关联的资源列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/common/tasks/{{task_id}}/resources/batch-query`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    任务id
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
  --task_type
    required    string    body    任务类型，包含如下
      - cluster_scan：集群扫描
      - iac_scan：iac扫描
  --cluster_scan_info.cluster_id
    optional    string    body    集群id
  --cluster_scan_info.cluster_name
    optional    string    body    集群名称
  --cluster_scan_info.cluster_type
    optional    string    body    集群类型，包含如下：
    - cce：CCE集群
    - ali：阿里云集群
    - tencent：腾讯云集群
    - azure：微软云集群
    - aws：亚马逊集群
    - self_built_hw：华为云自建集群
    - self_built_idc：IDC自建集群
  --cluster_scan_info.scan_status
    optional    string    body    集群的扫描状态，包含如下：
      - scanning：扫描中
      - success：扫描成功
      - failed：扫描失败
  --iac_scan_info.chart_name
    optional    string    body    chart包名称
  --iac_scan_info.file_name
    optional    string    body    文件名称
  --iac_scan_info.scan_status
    optional    string    body    文件的扫描状态，包含如下：
      - scanning：扫描中
      - success：扫描成功
      - failed：扫描失败
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ListTaskResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListTaskResources --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cluster_scan_info": {
      "cluster_id": "4axxxxf3-6xxc-4xxc-9xx3-099xxxxxx4c2",
      "cluster_name": "my-cluster",
      "cluster_type": "cce",
      "scan_status": "failed"
    },
    "iac_scan_info": {
      "chart_name": "chartName",
      "file_name": "fileName",
      "scan_status": "failed"
    },
    "task_type": "cluster_scan"
  },
  "path": {
    "project_id": "value",
    "task_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ListTaskResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    任务关联的资源数量
  cluster_scan_data_list.[N].cluster_name
    string    集群名称
  cluster_scan_data_list.[N].cluster_id
    string    集群id
  cluster_scan_data_list.[N].cluster_type
    string    集群类型，包含如下：
    - cce：CCE集群
    - ali：阿里云集群
    - tencent：腾讯云集群
    - azure：微软云集群
    - aws：亚马逊集群
    - self_built_hw：华为云自建集群
    - self_built_idc：IDC自建集群
  cluster_scan_data_list.[N].cluster_version
    string    集群版本
  cluster_scan_data_list.[N].scan_status
    string    集群的扫描状态，包含如下：
      - scanning：扫描中
      - success：扫描成功
      - failed：扫描失败
  cluster_scan_data_list.[N].start_time
    integer    该集群扫描开始的时间
  cluster_scan_data_list.[N].end_time
    integer    该集群扫描结束的时间
  cluster_scan_data_list.[N].scan_detail_list.[N].scan_type
    string    扫描项类型，包含如下
      - cluster_vul：集群漏洞
      - risk_assessment：风险评估
      - benchmark：安全合规
  cluster_scan_data_list.[N].scan_detail_list.[N].status
    string    扫描状态，包含如下：
      - scanning：扫描中
      - success：扫描成功
      - failed：扫描失败
  cluster_scan_data_list.[N].scan_detail_list.[N].failed_reason
    string    扫描失败的原因
  iac_scan_data_list.[N].file_name
    string    文件名称
  iac_scan_data_list.[N].file_type
    string    文件类型，包含如下
      - dockerfile：Dockerfile文件
      - k8s_yaml：k8s yaml文件
  iac_scan_data_list.[N].chart_name
    string    chart包名称
  iac_scan_data_list.[N].file_id
    string    文件ID，服务生成的文件唯一ID
  iac_scan_data_list.[N].file_size
    integer    文件大小
  iac_scan_data_list.[N].scan_status
    string    文件的扫描状态，包含如下：
      - scanning：扫描中
      - success：扫描成功
      - failed：扫描失败
  iac_scan_data_list.[N].failed_reason
    string    扫描失败的原因
  iac_scan_data_list.[N].start_time
    integer    扫描开始的时间
  iac_scan_data_list.[N].end_time
    integer    扫描结束的时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cluster_scan_data_list": [
    {
      "cluster_id": "4axxxxf3-6xxc-4xxc-9xx3-099xxxxxx4c2",
      "cluster_name": "my-cluster",
      "cluster_type": "cce",
      "cluster_version": "v1.28.2",
      "end_time": 1745311451000,
      "scan_detail_list": [
        {
          "failed_reason": "some error message.",
          "scan_type": "cluster_vul",
          "status": "failed"
        }
      ],
      "scan_status": "failed",
      "start_time": 1745311451000
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
