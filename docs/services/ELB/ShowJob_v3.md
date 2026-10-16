# ShowJob

用于查询实例复制、实例升级等异步接口任务的状态

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/elb/jobs/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    **参数解释**：任务ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
```

## 请求示例

```bash
hcloud ELB ShowJob/v3 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job.status
    string    任务状态
  job.begin_time
    string    任务开始时间
  job.end_time
    string    任务结束时间
  job.job_id
    string    任务ID
  job.job_type
    string    任务类型
  job.error_code
    string    任务的错误码
  job.error_msg
    string    任务的错误信息
  job.project_id
    string    项目ID
  job.resource_id
    string    **参数解释**：资源ID。
  job.sub_jobs.[N]
    array<string>    **参数解释**：子任务
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job": {
    "begin_time": "2024-03-23T08:20:42Z",
    "end_time": "2024-03-23T08:49:11Z",
    "error_code": "",
    "error_msg": "",
    "job_id": "ef6da45b-35d9-4c18-8c35-0b80d94ab9e6",
    "job_type": "UPGRADE",
    "project_id": "7b7705dce1e847b08b3b16dda67fec24",
    "resource_id": "9f5b432c-987e-4777-a1bc-6642be4b2b50",
    "status": "COMPLETE",
    "sub_jobs": [
      {
        "begin_time": "2024-03-23T08:47:11Z",
        "end_time": "2024-03-23T08:47:11Z",
        "entities": [
          {
            "resource_id": "9f5b432c-987e-4777-a1bc-6642be4b2b50",
            "resource_type": "loadbalancer"
          }
        ],
        "error_code": "",
        "error_msg": "",
        "job_id": "481a5ab3-b3ff-46fa-b074-d3b8e09ab9cb",
        "job_type": "UPGRADE_TRAFFIC_SWITCH",
        "project_id": "7b7705dce1e847b08b3b16dda67fec24",
        "resource_id": "9f5b432c-987e-4777-a1bc-6642be4b2b50",
        "status": "SUCCESS"
      },
      {
        "begin_time": "2024-03-23T08:20:42Z",
        "end_time": "2024-03-23T08:46:44Z",
        "entities": [
          {
            "resource_id": "9f5b432c-987e-4777-a1bc-6642be4b2b50",
            "resource_type": "loadbalancer"
          }
        ],
        "error_code": "",
        "error_msg": "",
        "job_id": "c4cf4e5b-fa53-427d-ad43-497e7a876c2e",
        "job_type": "UPGRADE_INIT",
        "project_id": "7b7705dce1e847b08b3b16dda67fec24",
        "resource_id": "9f5b432c-987e-4777-a1bc-6642be4b2b50",
        "status": "SUCCESS"
      },
      {
        "begin_time": "2024-03-23T08:49:11Z",
        "end_time": "2024-03-23T08:49:11Z",
        "entities": [
          {
            "resource_id": "9f5b432c-987e-4777-a1bc-6642be4b2b50",
            "resource_type": "loadbalancer"
          }
        ],
        "error_code": "",
        "error_msg": "",
        "job_id": "ee56e027-5d52-4bd9-abba-9821a742a466",
        "job_type": "UPGRADE_COMPLETE",
        "project_id": "7b7705dce1e847b08b3b16dda67fec24",
        "resource_id": "9f5b432c-987e-4777-a1bc-6642be4b2b50",
        "status": "SUCCESS"
      }
    ]
  },
  "request_id": "39551f69-3c49-4200-8ad3-73f9a8b4a3e4"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
