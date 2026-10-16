# ShowEnvByName

该接口用于查询环境详情。

- 云服务：AOM（AOM）
- 接口版本：v3
- 请求方式：`GET /v1/environments/name/{{environment_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --environment_name
    required    string    path    环境名称
  --component_id
    required    string    query    组件id
  --region
    required    string    query    环境region
```

## 请求示例

```bash
hcloud AOM ShowEnvByName/v3 --cli-profile=profileName --environment_name=value --component_id=value --region=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  aom_id
    string    aomId
  component_id
    string    组件Id
  create_time
    string    创建时间
  creator
    string    创建者
  description
    string    描述
  env_id
    string    环境Id
  env_name
    string    环境名称
  env_tags.[N].tag_id
    string    标签Id
  env_tags.[N].tag_name
    string    标签名称
  env_type
    string    环境类型
  eps_id
    string    企业项目Id
  modified_time
    string    修改时间
  modifier
    string    修改者
  os_type
    string    os类型
  region
    string    区域
  register_type
    string    注册方式
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "aom_id": null,
  "component_id": "28c600be47374b9697404b0f58263d1c",
  "create_time": "2023-02-03 11:17:19",
  "creator": "xxx",
  "description": "环境描述",
  "env_id": "530312e8bd7c4674b0af6d4beb2e23c6",
  "env_name": "environment1",
  "env_tags": null,
  "env_type": "DEV",
  "eps_id": null,
  "modified_time": "2023-02-03 11:17:19",
  "modifier": "xxx",
  "os_type": "LINUX",
  "region": "xxx",
  "register_type": "API"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
