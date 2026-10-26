# ShowResourceCopiesSummary

get copies summary

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/copy-summary`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    账号ID
  --copy_type
    optional    string    query    副本类型
  --end_time
    optional    string    query    统计截止时间。格式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  --region_id
    optional    string    query    区域ID
  --resource_type
    optional    string    query    资源类型
  --start_time
    optional    string    query    统计起始时间。格式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BCC ShowResourceCopiesSummary --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCC ShowResourceCopiesSummary --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "copy_type": "value",
    "end_time": "value",
    "region_id": "value",
    "resource_type": "value",
    "start_time": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BCC ShowResourceCopiesSummary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  eps_id
    string    企业项目ID
  region_id
    string    区域ID
  resource_type
    string    资源类型：Server-云服务器，Volume-云硬盘，Sfs-Turbo-高性能文件存储，Workspace-云桌面，MySQL-MySQL，PostgreSQL-PostgreSQL，SQLServer-SQLServer，MariaDB-MariaDB，GaussDB-GaussDB
  copy_type
    string    副本类型
  total_copy_counts
    integer    总副本数
  completed_copy_counts
    integer    完成的备份总数, key -> ResourceCopyStatisticsKeyEnum.COMPLETED.getValue()
  failed_copy_counts
    integer    失败的备份总数, key -> ResourceCopyStatisticsKeyEnum.FAILED.getValue()
  summary.[N].statistic_date
    string    统计日期
  summary.[N].total_copy_counts
    integer    当前统计日期内的备份总数
  summary.[N].completed_copy_counts
    integer    当前统计日期内的完成备份总数, key -> ResourceCopyStatisticsKeyEnum.COMPLETED.getValue()
  summary.[N].failed_copy_counts
    integer    当前统计日期内的失败备份总数, key -> ResourceCopyStatisticsKeyEnum.FAILED.getValue()
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "completed_copy_counts": 1,
  "copy_type": null,
  "eps_id": null,
  "failed_copy_counts": 1,
  "region_id": null,
  "resource_type": null,
  "summary": [
    {
      "completed_copy_counts": 1,
      "failed_copy_counts": 1,
      "summary_date": "2025-03-15T00:00:00+0000",
      "total_copy_counts": 2
    }
  ],
  "total_copy_counts": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
