# ShowHealthCompareJobList

查询健康对比列表。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/jobs/{{job_id}}/health-compare-jobs`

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
    optional    integer    query    每页显示的条目数量。默认为10，取值范围【1-1000】
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset 大于等于 0。默认为0
  --status
    optional    string    query    状态，不传查询所有状态。
    - WAITING_FOR_RUNNING：等待启动中
    - RUNNING：运行中
    - SUCCESSFUL：完成
    - FAILED：失败
    - CANCELLED：已取消
    - TIMEOUT_INTERRUPT：超时中断
    - FULL_DOING：全量校验中
    - INCRE_DOING：增量校验中
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DRS ShowHealthCompareJobList/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ShowHealthCompareJobList/v5 --skeleton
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
    "offset": 1,
    "status": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DRS ShowHealthCompareJobList/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  compare_jobs.[N].id
    string    对比任务ID。
  compare_jobs.[N].type
    string    对比类型：
    - object_comparison：对象对比。
    - lines：行对比。
    - account：用户对比。
  compare_jobs.[N].status
    string    状态。
    - WAITING_FOR_RUNNING：等待启动中
    - RUNNING：运行中
    - SUCCESSFUL：完成
    - FAILED：失败
    - CANCELLED：已取消
    - TIMEOUT_INTERRUPT：超时中断
    - FULL_DOING：全量校验中
    - INCRE_DOING：增量校验中
  compare_jobs.[N].start_time
    string    对比开始时间，UTC时间。
  compare_jobs.[N].end_time
    string    对比结束时间，UTC时间。
  compare_jobs.[N].compute_type
    string    对比计算资源。
  compare_jobs.[N].database_info
    object    灾备数据库信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "compare_jobs": [
    {
      "compute_type": "drs",
      "end_time": "2024-04-09T13:00:07Z",
      "id": "aac1024c-1b51-4fae-ae12-6ff69775d80b",
      "start_time": "2024-04-09T13:00:01Z",
      "status": "SUCCESSFUL",
      "type": "lines,account,object_comparison"
    }
  ],
  "count": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
