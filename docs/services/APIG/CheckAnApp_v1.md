# CheckAnApp

校验app是否存在，非APP所有者可以调用该接口校验APP是否真实存在。该接口只展示app的基本信息id、name、remark，其他信息不显示。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`GET /v1.0/apigw/apps/validation/{{app_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --app_id
    required    string    path    APP的编号
```

## 请求示例

```bash
hcloud APIG CheckAnApp/v1 --cli-profile=profileName --app_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    名称
  remark
    string    描述
  id
    string    编号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "14b399ac-967f-4115-bb62-c0346b4537e9",
  "name": "app_001",
  "remark": "第一个APP"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
