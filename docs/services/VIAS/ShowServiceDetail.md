# ShowServiceDetail

获取服务详情

- 云服务：VIAS（VIAS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/algorithm/services/{{service_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service_id
    required    string    path    服务ID
```

## 请求示例

```bash
hcloud VIAS ShowServiceDetail --cli-profile=profileName --project_id=value --service_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  service_id
    string    服务ID
  service_name
    string    服务名称
  logo
    string    算法图标，Base64编码格式的字符串，非空时返回
  function_version
    string    功能版本
  release_flag
    boolean    是否已发布，取值为“true”或者“false”
  description
    string    算法描述，非空时返回
  created_at
    integer    创建时间
  updated_at
    integer    更新时间
  release_at
    integer    发布时间
  api
    string    API
  pool_id
    string    资源池ID
  alg_name
    string    算法名称
  alg_id
    string    算法ID
  request_mode
    string    请求模式，取值为“sync”或者“async”
  package_name
    string    算法包名称
  package_id
    string    算法包ID
  alg_version
    string    算法版本
  alg_versions.[N]
    array<string>    算法历史版本
  diagram
    string    算法场景图，Base64编码格式的字符串，非空时返回
  service_api_list.[N].request_type
    string    请求类型，get, post
  service_api_list.[N].zh
    string    中文描述
  service_api_list.[N].en
    string    英文描述
  service_api_list.[N].request_url
    string    请求url
  deployment_constraints.request_mode
    string    请求模式，取值为“sync”或者“async”
  deployment_constraints.cpu_type
    string    CPU类型，取值为“x86_64”或者“aarch64”
  deployment_constraints.accelerators.[N].type
    string    加速卡类型
  deployment_constraints.accelerators.[N].name
    string    加速卡名称
  deployment_constraints.accelerators.[N].cuda_version
    string    CUDA版本
  deployment_constraints.accelerators.[N].driver_version_section
    string    昇腾驱动版本
  deployment_constraints.input_types.[N]
    array<string>    支持的输入类型，列表元素取值为“OBS”、“URL”、“Restful”、“VCN”、“EdgeCamera”
  deployment_constraints.output_types.[N]
    array<string>    支持的输出类型，列表元素取值为“OBS”、“DIS”或者“Webhook”
  deployment_constraints.service_config
    string    服务启动参数
  deployment_constraints.task_config
    string    作业配置参数
  company
    string    厂商名称
  tags.[N]
    array<string>    应用场景标签
  deploy_type
    string    部署类型，取值为“cloud”或者“edge”
  alg_class
    string    算法类别，取值为“self”或者“partner”
  alg_status
    string    算法状态，取值为“service_running”、“service_deploying”、“service_failed”、“service_stopping”、“service_stopped”、“service_upgrading”、“service_finished”、“service_concerning”或者“not_deployed”
  error_msg
    string    服务异常信息，非空时返回
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alg_id": "068ed4d8-077e-4ec9-aa19-bc******e925",
  "alg_name": "边缘入侵检测",
  "alg_scene": "other",
  "alg_version": "1.0.1",
  "alg_versions": [],
  "api": "c-int******ion-edge",
  "created_at": 1680008856502,
  "deploy_type": "edge",
  "deployment_constraints": {
    "accelerators": [
      {
        "cuda_version": "cuda 10.2",
        "name": "Tnt004",
        "type": "gp"
      }
    ],
    "cpu_type": "x86_64",
    "input_types": [
      "Restful",
      "VCN",
      "EdgeCamera"
    ],
    "output_types": [
      "Webhook"
    ],
    "request_mode": "async",
    "service_config": "\u003c?xml version=\"1.0\" encoding=\"UTF-8\"?\u003e\u003calgorithm\u003e\u003cdeployConfig\u003e \u003cparam name=\"sub_scene\" titleCn=\"子场景\" titleEn=\"sub scene\" required=\"false\" type=\"String\" default=\"common\"/\u003e\u003c/deployConfig\u003e\u003c/algorithm\u003e",
    "task_config": "\u003calgorithm\u003e\u003cconfig\u003e\u003ccommon/\u003e\u003c/config\u003e\u003c/algorithm\u003e"
  },
  "diagram": "data:image/png;base64,xxxxxx",
  "function_version": "1.0",
  "logo": "data:image/png;base64,xxxxxx",
  "package_id": "9a2423e3-02d3-4305-b491-d6******51bd",
  "pool_id": "ed9f128bf7d04f5683f0ef******a255",
  "release_at": 1680004378199,
  "release_flag": true,
  "service_api_list": [
    {
      "en": "create task",
      "request_type": "POST",
      "request_url": "/v2/41be0da3412b4a569409dcec43983908/services/c-int******ion-edge/tasks",
      "zh": "创建作业"
    },
    {
      "en": "task detail",
      "request_type": "GET",
      "request_url": "/v2/41be0da3412b4a569409dcec43983908/tasks/{task_id}",
      "zh": "作业详情"
    },
    {
      "en": "task list",
      "request_type": "GET",
      "request_url": "/v2/41be0da3412b4a569409dcec43983908/tasks",
      "zh": "作业列表"
    },
    {
      "en": "delete task",
      "request_type": "DELETE",
      "request_url": "/v2/41be0da3412b4a569409dcec43983908/tasks/{task_id}",
      "zh": "删除作业"
    },
    {
      "en": "start task",
      "request_type": "PUT",
      "request_url": "/v2/41be0da3412b4a569409dcec43983908/tasks/{task_id}/action/start",
      "zh": "作业启动"
    },
    {
      "en": "stop task",
      "request_type": "PUT",
      "request_url": "/v2/41be0da3412b4a569409dcec43983908/tasks/{task_id}/action/stop",
      "zh": "作业停止"
    }
  ],
  "service_id": "331bcb4a-5b3c-4e67-87cc-6c******d77b",
  "service_name": "边缘入侵检测",
  "updated_at": 1680004378199
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
