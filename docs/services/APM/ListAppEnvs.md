# ListAppEnvs

获取组件下的环境列表。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`GET /v1/apm2/openapi/cmdb/envs/get-app-envs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-business-id
    required    integer    header    应用id。
  --app_id
    required    integer    query    组件id。
```

## 请求示例

```bash
hcloud APM ListAppEnvs --cli-profile=profileName --x-business-id=1 --app_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  envs.[N].id
    integer    环境id。
  envs.[N].gmt_create
    string    创建时间。
  envs.[N].gmt_modify
    string    修改时间。
  envs.[N].app_id
    integer    组件id。
  envs.[N].business_name
    string    应用名称。
  envs.[N].inner_domain_id
    integer    租户id。
  envs.[N].name
    string    环境名称。
  envs.[N].is_default
    boolean    是否是默认环境。
  envs.[N].app_name
    string    组件名称。
  envs.[N].business_id
    integer    应用id。
  envs.[N].region
    string    区域。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "envs": [
    {
      "app_id": 11,
      "app_name": null,
      "business_id": 162,
      "business_name": null,
      "default": false,
      "gmt_create": null,
      "gmt_modify": null,
      "id": 11,
      "inner_domain_id": null,
      "is_default": false,
      "name": "suzhou-roma-2",
      "region": "suzhou-roma-2"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
