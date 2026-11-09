# ShowJobs

查询Job详情

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/geip/jobs/{{job_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Apig-AppCode
    required    string    header    the jwt token. get it from API-GW service
  --domain_id
    required    string    path    租户账号ID，获取租户账号ID请参见[租户账号ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)
  --job_id
    required    string    path    job_id
  --fields
    optional    array    query    - 功能说明：展示字段
    - 约束：若选择了展示字段，则响应体只会返回选中的字段返回
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GEIP ShowJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP ShowJobs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "value",
    "job_id": "value"
  },
  "query": {
    "fields": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GEIP ShowJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    本次请求的编号
  job
    string    job对象
  job.id
    string    Job的ID
  job.action
    string    处理规则
  job.status
    string    状态
  job.error_task
    string    error_task
  job.error_code
    string    error_code
  job.error_message
    string    error_message
  job.start_time
    string    起始时间
  job.end_time
    string    结束时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job": {
    "action": "CreateGEIPGraph",
    "end_time": "2023-12-12T07:37:36Z",
    "error_code": null,
    "error_message": null,
    "error_task": null,
    "id": "1318b3c3-75a1-46e7-845f-0562d07de7e0",
    "start_time": "2023-12-12T07:37:36Z",
    "status": "FINISH_SUCC"
  },
  "request_id": "ce9c7dfb77ee01f7987a86030650be4f"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
