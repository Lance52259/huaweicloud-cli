# ShowPrivateZoneNameServer

当您的内网域名创建成功后，您可以通过调用此接口查询内网域名的名称服务器信息，包括优先级、DNS服务器地址等。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`GET /v2/zones/{{zone_id}}/nameservers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --zone_id
    required    string    path    **参数解释：**
    域名ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud DNS ShowPrivateZoneNameServer --cli-profile=profileName --zone_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  nameservers.[N].priority
    integer    **参数解释：**
    优先级。如果priority的值为“1”，表示会第一个采用该域名服务器进行解析。
    **取值范围：**
    不涉及。
  nameservers.[N].address
    string    **参数解释：**
    DNS服务器地址。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "nameservers": [
    {
      "address": "100.125.0.81",
      "priority": 1
    },
    {
      "address": "100.125.0.82",
      "priority": 2
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
