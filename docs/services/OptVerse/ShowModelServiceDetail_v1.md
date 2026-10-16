# ShowModelServiceDetail

获取模型服务详情。

- 云服务：OptVerse（OptVerse）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/model-service/services/{{service_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service_id
    required    string    path    **参数解释**：
    模型服务ID。
    **约束限制**：
    不涉及
    **取值范围**：
    仅支持字母、数字、中划线和下划线，长度为[1-128]个字符。
    **默认取值**：
    不涉及
```

## 请求示例

```bash
hcloud OptVerse ShowModelServiceDetail/v1 --cli-profile=profileName --project_id=value --service_id=value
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
