# ListVulScanTask

查询漏洞扫描任务列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/vulnerability/scan-tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    主机所属的企业项目ID。
    开通企业项目功能后才需要配置企业项目。
    企业项目ID默认取值为“0”，表示默认企业项目。如果需要查询所有企业项目下的主机，请传参“all_granted_eps”。如果您只有某个企业项目的权限，则需要传递该企业项目ID，查询该企业项目下的主机，否则会因权限不足而报错。
  --limit
    optional    integer    query    每页显示个数
  --max_start_time
    optional    integer    query    扫描任务开始时间的最大值
  --min_start_time
    optional    integer    query    扫描任务开始时间的最小值
  --offset
    optional    integer    query    偏移量：指定返回记录的开始位置
  --scan_type
    optional    string    query    扫描任务的类型，包含如下：
      -manual : 手动扫描任务
      -schedule : 定时扫描任务
  --task_id
    optional    string    query    扫描任务ID
```

## 请求示例

1. 执行 `hcloud HSS ListVulScanTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListVulScanTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "max_start_time": 1,
    "min_start_time": 1,
    "offset": 1,
    "scan_type": "value",
    "task_id": "value"
  }
}
```

```bash
hcloud HSS ListVulScanTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    总数
  data_list.[N].id
    string    任务ID
  data_list.[N].scan_type
    string    扫描任务的类型，包含如下：
      -manual : 手动扫描任务
      -schedule : 定时扫描任务
  data_list.[N].start_time
    integer    扫描任务开始的时间
  data_list.[N].end_time
    integer    扫描任务结束的时间
  data_list.[N].scan_vul_types.[N]
    array<string>    漏洞类型，包含如下：
      - linux_vul : linux漏洞
      - windows_vul : windows漏洞
      - web_cms : Web-CMS漏洞
      - app_vul : 应用漏洞
      - urgent_vul : 应急漏洞
  data_list.[N].status
    string    扫描任务的执行状态，包含如下：
      -running : 扫描中
      -finished : 扫描完成
  data_list.[N].scanning_host_num
    integer    该任务处于扫描中状态的主机数量
  data_list.[N].success_host_num
    integer    该任务已扫描成功的主机数量
  data_list.[N].failed_host_num
    integer    该任务已扫描失败的主机数量
  data_list.[N].estimated_time
    integer    预计完成时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "end_time": 1679042408295,
      "failed_host_num": 1,
      "id": "2b31ed520xxxxxxebedb6e57xxxxxxxx",
      "scan_type": "manual",
      "scan_vul_types": [
        "linux_vul"
      ],
      "scanning_host_num": 1,
      "start_time": 1679042408195,
      "status": "running",
      "success_host_num": 1
    }
  ],
  "total_num": 10
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
