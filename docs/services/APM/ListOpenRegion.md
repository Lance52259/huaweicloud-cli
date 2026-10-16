# ListOpenRegion

该接口用于查询用户开通的region信息。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`GET /v1/apm2/openapi/region/get-opened-region`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud APM ListOpenRegion --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  region_list.[N].region_id
    string    区域id。
  region_list.[N].region_name
    string    区域名称。
  region_list.[N].region
    string    区域。
  region_list.[N].project_id
    string    企业项目id。
  region_list.[N].status
    string    区域状态。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "region_list": [
    {
      "project_id": "c6******7b",
      "region": "cn-north-7",
      "region_id": "cn-north-7",
      "region_name": "乌兰察布二零三",
      "status": "NORMAL_STATUS"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
