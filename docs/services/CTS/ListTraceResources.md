# ListTraceResources

查询事件的资源类型列表。

- 云服务：CTS（CTS）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/resources`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账户id，参见《云审计服务API参考》“获取账号ID和项目ID”章节。
```

## 请求示例

```bash
hcloud CTS ListTraceResources --cli-profile=profileName --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].service_type
    string    云服务类型。必须为已对接CTS的云服务的英文缩写，且服务类型一般为大写字母。
  resources.[N].resource.[N]
    array<string>    云服务对应的资源类型列表。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "resource": [
        "trace",
        "notification",
        "tracker"
      ],
      "service_type": "CTS"
    },
    {
      "resource": [
        "xxxx1",
        "xxxx2"
      ],
      "service_type": "AOM"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
