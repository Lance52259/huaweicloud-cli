# ShowMasterAddress

根据region名称获取该region下的master服务podlb地址信息。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`GET /v1/apm2/openapi/systemmng/get-master-address`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --region_name
    required    string    query    region英文名称。
```

## 请求示例

```bash
hcloud APM ShowMasterAddress --cli-profile=profileName --region_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  region_name
    string    region的英文名称。
  master_address
    string    APMmaster服务对外暴露的地址，提供服务注册和心跳上报。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "master_address": "https://*.*.*.*:31333",
  "region_name": "cn-north-4"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
