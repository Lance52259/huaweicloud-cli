# ListBusiness

该接口用于查询对应用户下的应用。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`GET /v1/apm2/openapi/cmdb/business/get-business-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud APM ListBusiness --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  business_nodes.[N].default
    boolean    默认应用。
  business_nodes.[N].display_name
    string    应用展示名称。
  business_nodes.[N].eps_id
    string    企业项目的id。
  business_nodes.[N].gmt_create
    string    创建时间。
  business_nodes.[N].gmt_modify
    string    修改时间。
  business_nodes.[N].id
    integer    应用id。
  business_nodes.[N].inner_domain_id
    integer    内部租户id。
  business_nodes.[N].is_default
    boolean    是否是默认的应用。
  business_nodes.[N].name
    string    应用的英文名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "business_nodes": [
    {
      "default": true,
      "display_name": "apm2",
      "eps_id": "**********",
      "gmt_create": null,
      "gmt_modify": null,
      "id": 2,
      "inner_domain_id": 1,
      "is_default": true,
      "name": "apm2"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
