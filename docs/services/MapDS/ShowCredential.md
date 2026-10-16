# ShowCredential

该接口用于查询访问地图数据服务的凭证。

- 云服务：MapDS（MapDS）
- 接口版本：v1
- 请求方式：`GET /v1/map/credentials`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud MapDS ShowCredential --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  credentials.[N].uuid
    string    凭证id
  credentials.[N].key
    string    凭证value
  credentials.[N].create_time
    string    凭证创建时间
  credentials.[N].description
    string    凭证描述
  credentials.[N].status
    string    凭证状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "credentials": [
    {
      "create_time": "2020-01-08T06:26:08.123059Z",
      "description": "",
      "status": "ACTIVE",
      "uuid": "LOSZM4YRVLKOY9E8X..."
    },
    {
      "create_time": "2020-01-08T06:25:19.014028Z",
      "description": "",
      "status": "ACTIVE",
      "uuid": "P83EVBZJMXCYTMU..."
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
