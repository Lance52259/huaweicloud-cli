# ShowModelServiceList

获取模型服务列表。

- 云服务：OptVerse（OptVerse）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/model-service/services`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --asset_id
    optional    string    query    推理服务所关联的模型ID
  --asset_sub_type
    optional    string    query    推理服务所关联的模型子类型
  --asset_type
    optional    string    query    推理服务所关联的模型类型
  --chip_type
    optional    string    query    芯片类型
  --infer_type
    optional    string    query    推理类型，分为online和edge
  --limit
    optional    integer    query    返回限制个数，取值范围[1-1000]，默认值100
  --model_name
    optional    string    query    模型名称，支持模糊匹配
  --offset
    optional    integer    query    偏移量，取值范围[0,100000000]，默认值0
  --platform
    optional    string    query    部署平台，Modelarts或者CCE
  --service_name
    optional    string    query    服务名称，支持模糊匹配
  --sort_dir
    optional    string    query    **参数解释**：
    排序规则。
    **约束限制**：
    不涉及
    **取值范围**：
    - DESC：降序。
    - ASC：升序。
    **默认取值**：
    DESC
  --status
    optional    string    query    服务状态，INIT/DEPLOYING/RUNNING/SUCCEEDED/FAILED/STOPPED/PENDING/CANCELLED/WAITING
  --use_type
    optional    string    query    使用类型，private表示用户创建的服务，public表示预置服务
```

## 请求示例

1. 执行 `hcloud OptVerse ShowModelServiceList/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OptVerse ShowModelServiceList/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "asset_id": "value",
    "asset_sub_type": "value",
    "asset_type": "value",
    "chip_type": "value",
    "infer_type": "value",
    "limit": 1,
    "model_name": "value",
    "offset": 1,
    "platform": "value",
    "service_name": "value",
    "sort_dir": "value",
    "status": "value",
    "use_type": "value"
  }
}
```

```bash
hcloud OptVerse ShowModelServiceList/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    推理服务总数
  services.[N].service_id
    string    服务ID
  services.[N].service_name
    string    服务名称
  services.[N].service_desc
    string    服务描述
  services.[N].status
    string    服务状态，INIT/RUNNING/STOPPED/FAILED
  services.[N].infer_type
    string    推理类型，分为online和edge
  services.[N].device_type
    string    设备类型
  services.[N].chip_type
    string    芯片类型
  services.[N].request_mode
    string    请求类型
  services.[N].asset_id
    string    推理服务所关联的模型ID
  services.[N].asset_name
    string    推理服务所关联的模型名称
  services.[N].asset_type
    string    推理服务所关联的模型类型
  services.[N].asset_sub_type
    string    推理服务所关联的模型子类型
  services.[N].api_url
    string    API调用地址
  services.[N].chat_id
    string    关联对话ID
  services.[N].user_id
    string    模型部署服务的用户ID
  services.[N].user_name
    string    模型部署服务的用户名称
  services.[N].platform
    string    部署平台，Modelarts或者CCE
  services.[N].train_obs_output
    string    训练产物OBS地址
  services.[N].use_type
    string    使用类型，private表示用户创建的服务，public表示预置服务
  services.[N].service_config.custom_spec.cpu
    string    CPU核数
  services.[N].service_config.custom_spec.gpu
    string    GPU个数
  services.[N].service_config.custom_spec.ascend
    string    昇腾芯片个数
  services.[N].service_config.custom_spec.memory
    string    内存大小
  services.[N].service_config.user_env.{*}
    string    部署环境变量，Map格式
  services.[N].service_config.instance_count
    integer    部署实例个数，取值范围[1-10]，默认值1
  services.[N].service_config.request_size_limit
    integer    请求大小限制，取值范围[1-64000]，默认值6400
  services.[N].service_config.request_limit_per_second
    integer    请求QPS限制，取值范围[1-10000]，默认值100
  services.[N].service_config.request_timeout
    integer    请求超时时间，取值范围[1-120000]，默认值120000，单位毫秒
  services.[N].create_time
    integer    创建时间
  services.[N].update_time
    integer    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "services": [
    {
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
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
