# ShowJobStatus

云服务操作异步查询接口：云运营系统通过此接口，异步查询云服务的操作结果。


- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`GET /v1/{{tenantId}}/jobs/{{jobId}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Project_Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息, 与路径参数中的项目ID相同。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --jobId
    required    string    path    任务Id
  --tenantId
    required    string    path    租户Id
```

## 请求示例

1. 执行 `hcloud MPC ShowJobStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC ShowJobStatus --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "jobId": "value",
    "tenantId": "value"
  }
}
```

```bash
hcloud MPC ShowJobStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job.jobId
    string    任务Id
  job.jobType
    integer    任务类型
  job.jobStatus
    integer    任务状态
  job.entities.[N].resourceId
    string    资源Id
  job.entities.[N].resourceName
    string    资源名称
  job.entities.[N].cloudServiceType
    string    云服务类型编码
  job.entities.[N].resourceType
    string    资源类型
  job.entities.[N].resourceSpecCode
    string    资源规格编码
  job.entities.[N].specType
    string    规格类型
  job.entities.[N].specSize
    number    规格属性大小
  job.entities.[N].measure
    integer    规格属性的单位
  job.entities.[N].processedTime
    string    处理时间
  job.entities.[N].isMainResource
    integer    是否主要资源
  job.entities.[N].mainResources.[N].relativeResourceId
    string    关联资源Id
  job.entities.[N].mainResources.[N].relativeResourceName
    string    关联资源名称
  job.entities.[N].mainResources.[N].relativeCloudServiceType
    string    关联云服务名称
  job.entities.[N].subResources.[N].relativeResourceId
    string    关联资源Id
  job.entities.[N].subResources.[N].relativeResourceName
    string    关联资源名称
  job.entities.[N].subResources.[N].relativeCloudServiceType
    string    关联云服务名称
  job.entities.[N].extendParams
    string    扩展参数
  job.beginTime
    string    任务开始时间
  job.endTime
    string    任务结束时间
  job.executeCode
    string    任务运行代码
  job.executeMessage
    string    任务运行信息
  retCode
    string    任务返回码
  retSuccess
    string    任务信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job": {
    "beginTime": "string",
    "endTime": "string",
    "entities": [
      {
        "cloudServiceType": "string",
        "extendParams": "string",
        "isMainResource": 0,
        "mainResources": [
          {
            "relativeCloudServiceType": "string",
            "relativeResourceId": "string",
            "relativeResourceName": "string"
          }
        ],
        "measure": 0,
        "processedTime": "string",
        "resourceId": "string",
        "resourceName": "string",
        "resourceSpecCode": "string",
        "resourceType": "string",
        "specSize": 0,
        "specType": "string",
        "subResources": [
          {
            "relativeCloudServiceType": "string",
            "relativeResourceId": "string",
            "relativeResourceName": "string"
          }
        ]
      }
    ],
    "executeCode": "string",
    "executeMessage": "string",
    "jobId": "string",
    "jobStatus": 0,
    "jobType": 0,
    "subJobs": [
      null
    ]
  },
  "retCode": "string",
  "retSuccess": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
