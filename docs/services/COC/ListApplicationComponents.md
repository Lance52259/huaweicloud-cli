# ListApplicationComponents

查询组件。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/components`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    required    integer    query    最大的返回数量。
  --application_id
    optional    string    query    应用id。
  --marker
    optional    string    query    分页参数，上一页请求最后一个id。
```

## 请求示例

```bash
hcloud COC ListApplicationComponents --cli-profile=profileName --limit=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].id
    string    CMDB分配的uuid。
  data.[N].name
    string    名称。
  data.[N].code
    string    code。
  data.[N].domain_id
    string    租户id。
  data.[N].application_id
    string    应用id。
  data.[N].ep_id
    string    企业项目id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "application_id": "string",
      "code": "string",
      "domain_id": "string",
      "ep_id": "string",
      "id": "string",
      "name": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
