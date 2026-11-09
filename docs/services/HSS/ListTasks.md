# ListTasks

查询任务列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/common/tasks/batch-query`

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
  --cluster_scan_info.scan_type_list.[N]
    optional    array<string>    body    扫描项类型，包含如下
      - cluster_vul：集群漏洞
      - risk_assessment：风险评估
      - benchmark：安全合规
  --end_create_time
    optional    integer    body    按任务创建时间范围查询时的结束时间
  --iac_scan_info.file_type
    optional    string    body    文件类型，包含如下
      - dockerfile：Dockerfile文件
      - k8s_yaml：k8s yaml文件
  --sort_dir
    optional    string    body    排序方式，包含如下
      - desc：降序
      - asc: 升序
  --sort_key
    optional    string    body    排序字段，包含如下
      - start_time：任务开始时间
  --start_create_time
    optional    integer    body    按任务创建时间范围查询时的起始时间
  --task_id
    optional    string    body    本次创建任务的id
  --task_name
    optional    string    body    模糊匹配任务名称
  --task_status
    optional    string    body    任务状态，包含如下
      - ready：等待执行
      - running：运行中
      - finished：任务结束
  --trigger_type
    optional    string    body    任务触发类型，包含如下
      - manual：手动创建的任务
      - schedule：定时任务
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ListTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListTasks --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cluster_scan_info": {
      "scan_type_list": [
        {}
      ]
    },
    "end_create_time": 1745311451000,
    "iac_scan_info": {
      "file_type": "dockerfile"
    },
    "sort_dir": "desc",
    "sort_key": "start_time",
    "start_create_time": 1745311451000,
    "task_id": "d8xxxx05-8xx5-4xx0-9xx6-c3dbxxxxxxac",
    "task_name": "taskName",
    "task_status": "running",
    "task_type": "cluster_scan",
    "trigger_type": "manual"
  },
  "path": {
    "project_id": "value"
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
hcloud HSS ListTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    任务列表数量
  data_list.[N].task_id
    string    本次创建任务的id
  data_list.[N].task_type
    string    任务类型，包含如下
      - cluster_scan：集群扫描
      - iac_scan：iac扫描
  data_list.[N].task_name
    string    任务名称
  data_list.[N].trigger_type
    string    任务触发类型，包含如下
      - manual：手动创建的任务
      - schedule：定时任务
  data_list.[N].task_status
    string    任务状态，包含如下
      - ready：等待执行
      - running：运行中
      - finished：任务结束
  data_list.[N].start_time
    integer    任务开始的时间
  data_list.[N].end_time
    integer    任务结束的时间
  data_list.[N].estimated_time
    integer    预计当前任务结束还需要的时间，单位为分钟
  data_list.[N].cluster_scan_info.scan_type_list.[N]
    array<string>    扫描项类型，包含如下
      - cluster_vul：集群漏洞
      - risk_assessment：风险评估
      - benchmark：安全合规
  data_list.[N].cluster_scan_info.scanning_cluster_num
    integer    当前任务处于扫描中的集群数量
  data_list.[N].cluster_scan_info.success_cluster_num
    integer    当前任务扫描成功的集群数量
  data_list.[N].cluster_scan_info.failed_cluster_num
    integer    当前任务扫描失败的集群数量
  data_list.[N].iac_scan_info.file_type
    string    文件类型，包含如下
      - dockerfile：Dockerfile文件
      - k8s_yaml：k8s yaml文件
  data_list.[N].iac_scan_info.scan_file_num
    integer    当前任务扫描的文件总数
  data_list.[N].iac_scan_info.success_file_num
    integer    当前任务扫描成功的文件数量
  data_list.[N].iac_scan_info.failed_file_num
    integer    当前任务扫描失败的文件数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "cluster_scan_info": {
        "failed_cluster_num": 1,
        "scan_type_list": [
          "cluster_vul"
        ],
        "scanning_cluster_num": 2,
        "success_cluster_num": 1
      },
      "end_time": 1745311451000,
      "estimated_time": 5,
      "start_time": 1745311451000,
      "task_id": "d8xxxx05-8xx5-4xx0-9xx6-c3dbxxxxxxac",
      "task_status": "running",
      "task_type": "cluster_scan",
      "trigger_type": "manual"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
