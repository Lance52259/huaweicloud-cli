# ListApps

获取组件列表。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`GET /v1/apm2/openapi/cmdb/apps/get-apps`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-business-id
    required    integer    header    应用id。
  --business_id
    required    integer    query    应用id。
```

## 请求示例

```bash
hcloud APM ListApps --cli-profile=profileName --x-business-id=1 --business_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apps.[N].id
    integer    组件id。
  apps.[N].gmt_create
    string    创建时间。
  apps.[N].gmt_modify
    string    修改时间。
  apps.[N].name
    string    组件名称。
  apps.[N].business_id
    integer    应用id。
  apps.[N].sub_business_id
    integer    子应用id。
  apps.[N].inner_domain_id
    integer    租户id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apps": [
    {
      "business_id": 162,
      "gmt_create": null,
      "gmt_modify": null,
      "id": 11,
      "inner_domain_id": null,
      "name": "apm-pu-task",
      "sub_business_id": 55
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
