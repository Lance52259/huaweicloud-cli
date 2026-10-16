# SetPrivateZoneProxyPattern

当您的内网域名创建成功后，您可以通过调用此接口设置开启或者关闭内网域名的子域名递归解析代理。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`POST /v2/zones/{{zone_id}}/actions/set-proxy-pattern`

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
  --proxy_pattern
    required    string    body    **参数解释：**
    内网域名的子域名递归解析代理模式。
    **约束限制：**
    不涉及。
    **取值范围：**
    - AUTHORITY：当前域名未开启递归解析代理
    - RECURSIVE：当前域名已开启递归解析代理
    
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud DNS SetPrivateZoneProxyPattern --cli-profile=profileName --zone_id=value --proxy_pattern=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
