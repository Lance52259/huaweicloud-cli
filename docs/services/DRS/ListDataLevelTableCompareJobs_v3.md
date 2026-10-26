# ListDataLevelTableCompareJobs

查询数据级表对比任务列表。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/jobs/{{job_id}}/table/compare`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --job_id
    required    string    path    任务ID。
  --limit
    optional    integer    query    每页显示的条目数量，最大值1000。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DRS ListDataLevelTableCompareJobs/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ListDataLevelTableCompareJobs/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DRS ListDataLevelTableCompareJobs/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  compare_jobs.[N].id
    string    对比任务ID。
  compare_jobs.[N].type
    string    对比类型。
    - lines：行数对比
    - contents：内容对比
    - random：抽样对比，当前仅支持gaussdbv5、gaussdbv5-to-postgresql、gaussdbv5ha-to-postgresql链路。
  compare_jobs.[N].options.{*}
    string    对比配置项，key-value形式。
    内容对比支持以下配置项：
    -	对比方式配置，key：contentCompareType，value：dynamic表示动态对比，static表示静态对比。
    -	lob字段对比类型配置，key：lobCompare，value：ignore表示忽略，length表示长度对比。
    
    行数对比支持以下配置项：
    -	对比策略配置，多表归一情况下适用，key：comparePolicy，value：normal表示正常对比，manyToOne表示多对一对比。
  compare_jobs.[N].start_time
    string    开始时间，UTC时间，例如：2020-09-01T18:50:20Z。
  compare_jobs.[N].end_time
    string    结束时间，UTC时间，例如：2020-09-01T18:50:20Z。
  compare_jobs.[N].status
    string    对比任务的状态。
    - RUNNING-运行中
    - WAITING_FOR_RUNNING-等待启动中
    - SUCCESSFUL-完成
    - FAILED-失败
    - CANCELLED-已取消
    - TIMEOUT_INTERRUPT-超时中断
    - FULL_DOING-全量校验中
    - INCRE_DOING-增量校验中
  compare_jobs.[N].export_status
    string    导出对比结果状态。
    - INIT：初始状态
    - EXPORTING：对比结果导出中
    - EXPORT_COMPLETE：对比结果导出完成
    - EXPORT_COMMON_FAILED：对比结果导出失败
  compare_jobs.[N].report_remain_seconds
    integer    导出比对结果有效期剩余时间。
  compare_jobs.[N].compare_job_tag.{*}
    string    对比任务的标签，当前仅涉及对比策略时返回。
  compare_jobs.[N].proportion_value
    string    抽样比例，对比类型为抽样对比时填写。
  compare_jobs.[N].database_info
    object    灾备数据库信息。
  count
    integer    任务数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "compareJobs": [
    {
      "end_time": "2024-03-14T06:31:14Z",
      "export_status": "INIT",
      "id": "48c6acb4-1473-48fd-8676-df3705758c27",
      "options": {},
      "report_remain_seconds": -1,
      "start_time": "2024-03-14T06:30:14Z",
      "status": "SUCCESSFUL",
      "type": "lines"
    },
    {
      "end_time": "2024-03-14T06:31:14Z",
      "export_status": "INIT",
      "id": "9e01bd96-e627-4538-a545-5f31d1c88e94",
      "options": {},
      "proportion_value": "1",
      "report_remain_seconds": -1,
      "start_time": "2024-03-14T06:30:14Z",
      "status": "SUCCESSFUL",
      "type": "lines"
    }
  ],
  "count": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.M00202",
  "error_msg": "The value of jobId is invalid."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
