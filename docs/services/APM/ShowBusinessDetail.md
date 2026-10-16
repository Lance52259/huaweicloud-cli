# ShowBusinessDetail

查询单个应用的详情。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`GET /v1/apm2/openapi/cmdb/business/get-business-detail/{{business_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-business-id
    required    integer    header    应用id。
  --business_id
    required    integer    path    应用id。
```

## 请求示例

```bash
hcloud APM ShowBusinessDetail --cli-profile=profileName --x-business-id=1 --business_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    应用id。
  gmt_create
    string    创建时间。
  gmt_modify
    string    修改时间。
  default
    boolean    是否是默认的应用。
  display_name
    string    应用的英文名称。
  name
    string    应用的展示名称。
  is_default
    boolean    是否是默认的应用。
  inner_domain_id
    integer    内部租户id。
  eps_id
    string    企业项目的id。
  creator_id
    integer    创建者的userId。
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
  "create_time": "2021-07-14 21:40:32",
  "create_time_timestamp": 1626270032000,
  "creator_id": null,
  "creator_name": "test",
  "default": false,
  "descp": "",
  "display_name": "LubanApm",
  "eps_id": "",
  "gmt_create": null,
  "gmt_modify": null,
  "id": 1,
  "inner_domain_id": 3,
  "is_default": false,
  "modify_time": "2021-07-14 21:40:47",
  "modify_time_timestamp": 1626270047000,
  "name": "LubanApm",
  "uuid": "9496a43*************7f4da0c1926"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
