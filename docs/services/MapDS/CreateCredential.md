# CreateCredential

该接口用于创建访问地图数据服务的凭证。

- 云服务：MapDS（MapDS）
- 接口版本：v1
- 请求方式：`POST /v1/map/credentials`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --credential.description
    optional    string    body    -
```

## 请求示例

```bash
hcloud MapDS CreateCredential --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  key
    string    凭证
  create_time
    string    创建凭证的时间UTC时间格式：YYYY-mm-dd'T'HH:mm:ss.SSSSSS'Z'，e.g. "2020-01-08T06:26:08.123059Z"
  description
    string    凭证的描述信息。
  status
    string    凭证状态“ACTIVE”
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "credential": {
    "create_time": "2020-01-08T06:25:19.014028Z",
    "description": "primary key in use",
    "key": "P83EVBZJMXCYTMUII...",
    "status": "ACTIVE"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
