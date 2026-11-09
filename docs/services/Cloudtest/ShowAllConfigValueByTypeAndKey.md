# ShowAllConfigValueByTypeAndKey

查询任务配置

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /v1/projects/{{service_id}}/service/config`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --service_id
    required    string    path    服务id
  --key
    required    string    query    配置项key
  --type
    required    string    query    配置项类型
```

## 请求示例

```bash
hcloud Cloudtest ShowAllConfigValueByTypeAndKey --cli-profile=profileName --service_id=value --key=value --type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  comments
    string    备注
  config_key
    string    配置键
  config_type
    string    配置类型
  config_value
    string    配置值
  create_time
    string    创建时间
  create_user
    string    创建者
  id
    string    UUID
  test_service_id
    string    服务id
  update_time
    string    修改时间
  update_user
    string    修改者
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"status\": \"ok\",\n    \"result\": {\n        \"id\": \"01ad7bd33be14553b1655ad4928df39e\",\n        \"createUser\": \"efdb403066474ab08836\",\n        \"createTime\": 1717559483000,\n        \"updateUser\": \"efdb403066474ab08836b9eeaaa23bca\",\n        \"updateTime\": 1717731833000,\n        \"testServiceId\": \"149b7214f4cd43b782b6f4b7cb091a3e\",\n        \"configType\": \"ServiceConfig\",\n        \"configKey\": \"task_clear_config_key\",\n        \"configValue\": \"{\\\"is_long_run\\\":\\\"1\\\"}\"\n    }\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
