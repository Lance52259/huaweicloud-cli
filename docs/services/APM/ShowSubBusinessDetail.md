# ShowSubBusinessDetail

查询单个子应用详情。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`GET /v1/apm2/openapi/cmdb/sub-business/get-sub-business-detail/{{sub_business_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-business-id
    required    integer    header    应用id。
  --sub_business_id
    required    integer    path    子应用id。
```

## 请求示例

```bash
hcloud APM ShowSubBusinessDetail --cli-profile=profileName --x-business-id=1 --sub_business_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    子应用id。
  gmt_create
    string    创建时间。
  gmt_modify
    string    修改时间。
  parent_id
    integer    父亲的子应用id。
  name
    string    子应用的英文名称。
  display_name
    string    子应用的展示名称。
  business_id
    integer    所属应用id。
  inner_domain_id
    integer    内部租户id。
  creator_id
    integer    创建者的userId。
  uuid
    string    应用的UUID。
  descp
    string    应用描述说明。
  create_time
    string    创建时间。
  modify_time
    string    修改时间。
  creator_name
    string    创建者的用户名。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "business_id": 6,
  "create_time": "2021-07-14 22:33:33",
  "create_time_timestamp": 1626273213000,
  "creator_id": null,
  "creator_name": "API",
  "descp": null,
  "display_name": "App",
  "gmt_create": null,
  "gmt_modify": null,
  "id": 8,
  "inner_domain_id": 3,
  "modify_time": "2021-07-14 22:33:33",
  "modify_time_timestamp": 1626273213000,
  "name": "App",
  "parent_id": null,
  "uuid": "6e59**************36072"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
