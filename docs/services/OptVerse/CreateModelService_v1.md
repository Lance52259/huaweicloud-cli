# CreateModelService

创建模型服务。

- 云服务：OptVerse（OptVerse）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/model-service/services`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --asset_id
    required    string    body    资产ID
  --infer_type
    required    string    body    **参数解释**：
    推理类型。
    **约束限制**：
    不涉及
    **取值范围**：
    * online：在线推理
    * edge：边缘推理
    **默认取值**：
    不涉及
  --name
    required    string    body    部署名称
  --platform
    required    string    body    **参数解释**：
    部署平台。
    **约束限制**：
    不涉及
    **取值范围**：
    * Modelarts：ModelArts平台
    * CCE：CCE平台
    **默认取值**：
    不涉及
  --request_mode
    required    string    body    推理类型
  --service_config.instance_count
    required    integer    body    部署实例个数，取值范围[1-10]，默认值1
  --chat_id
    optional    string    body    对话ID
  --description
    optional    string    body    描述
  --service_config.custom_spec.ascend
    optional    string    body    昇腾芯片个数
  --service_config.custom_spec.cpu
    optional    string    body    CPU核数
  --service_config.custom_spec.gpu
    optional    string    body    GPU个数
  --service_config.custom_spec.memory
    optional    string    body    内存大小
  --service_config.request_limit_per_second
    optional    integer    body    请求QPS限制，取值范围[1-10000]，默认值100
  --service_config.request_size_limit
    optional    integer    body    请求大小限制，取值范围[1-64000]，默认值6400
  --service_config.request_timeout
    optional    integer    body    请求超时时间，取值范围[1-120000]，默认值120000，单位毫秒
  --service_config.user_env.{*}
    optional    string    body    部署环境变量，Map格式
  --train_obs_output
    optional    string    body    训练产物OBS地址
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud OptVerse CreateModelService/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OptVerse CreateModelService/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "asset_id": "220795a9ac73c6ca5c848ab5f483f068",
    "chat_id": "220795a9ac73c6ca5c83232343555",
    "description": "this is a service",
    "infer_type": "online",
    "name": "test-service",
    "platform": "Modelarts",
    "request_mode": "REAL_TIME",
    "service_config": {
      "custom_spec": {
        "ascend": "string",
        "cpu": "string",
        "gpu": "string",
        "memory": "string"
      },
      "instance_count": 0,
      "request_limit_per_second": 0,
      "request_size_limit": 0,
      "request_timeout": 0,
      "user_env": {
        "{*}": "value"
      }
    },
    "train_obs_output": "obs://bucket-demo/"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud OptVerse CreateModelService/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  service_id
    string    服务ID
  service_name
    string    服务名称
  service_desc
    string    服务描述
  status
    string    服务状态，INIT/RUNNING/STOPPED/FAILED
  infer_type
    string    推理类型，分为online和edge
  device_type
    string    设备类型
  chip_type
    string    芯片类型
  request_mode
    string    请求类型
  asset_id
    string    推理服务所关联的模型ID
  asset_name
    string    推理服务所关联的模型名称
  asset_type
    string    推理服务所关联的模型类型
  asset_sub_type
    string    推理服务所关联的模型子类型
  api_url
    string    API调用地址
  chat_id
    string    关联对话ID
  user_id
    string    模型部署服务的用户ID
  user_name
    string    模型部署服务的用户名称
  platform
    string    部署平台，Modelarts或者CCE
  train_obs_output
    string    训练产物OBS地址
  use_type
    string    使用类型，private表示用户创建的服务，public表示预置服务
  service_config.custom_spec.cpu
    string    CPU核数
  service_config.custom_spec.gpu
    string    GPU个数
  service_config.custom_spec.ascend
    string    昇腾芯片个数
  service_config.custom_spec.memory
    string    内存大小
  service_config.user_env.{*}
    string    部署环境变量，Map格式
  service_config.instance_count
    integer    部署实例个数，取值范围[1-10]，默认值1
  service_config.request_size_limit
    integer    请求大小限制，取值范围[1-64000]，默认值6400
  service_config.request_limit_per_second
    integer    请求QPS限制，取值范围[1-10000]，默认值100
  service_config.request_timeout
    integer    请求超时时间，取值范围[1-120000]，默认值120000，单位毫秒
  create_time
    integer    创建时间
  update_time
    integer    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "api_url": "https://example.com/v1/project_id/optverse/infer/infer_id",
  "asset_id": "asset_id",
  "asset_sub_type": "INFER_MODEL",
  "asset_type": "MODEL",
  "chip_type": "Ascend910",
  "create_time": "2024-01-01T12:00:00Z",
  "device_type": "GPU",
  "infer_type": "online",
  "platform": "Modelarts",
  "request_mode": "real_time",
  "service_config": {
    "custom_spec": {
      "ascend": 1,
      "cpu": 8,
      "gpu": 1,
      "memory": "8Gi"
    },
    "instance_count": 1
  },
  "service_desc": "服务描述",
  "service_id": "service_id",
  "service_name": "service_name",
  "status": "RUNNING",
  "train_obs_output": "obs://bucket/output",
  "update_time": "2024-01-01T13:00:00Z",
  "user_id": "user_id",
  "user_name": "user_name"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
