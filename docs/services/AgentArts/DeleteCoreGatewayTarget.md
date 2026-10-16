# DeleteCoreGatewayTarget

永久删除指定目标服务。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`DELETE /v1/core/gateways/{{gateway_id}}/targets/{{target_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --gateway_id
    required    string    path    **参数解释：**
    网关的唯一标识符。
    网关ID获取方式：
    1. 进入AgentArts平台，在左侧导航栏选择“开发中心 > 组件库 ”，选择“网关”页签。
    2. 在网关列表中“网关名称/ID”处复制网关ID即可。
    **约束限制：**
    不涉及。
    **取值范围：**
    匹配标准的UUID格式（8-4-4-4-12的十六进制数字串，由连字符分隔），符合正则条件^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$。
    **默认取值：**
    不涉及。
  --target_id
    required    string    path    **参数解释：**
    目标服务的唯一标识符。
    **约束限制：**
    不涉及。
    **取值范围：**
    匹配标准的UUID格式（8-4-4-4-12的十六进制数字串，由连字符分隔），符合正则条件^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud AgentArts DeleteCoreGatewayTarget --cli-profile=profileName --gateway_id=value --target_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.02000002",
  "error_msg": "请求参数不正确"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AgentArts.02000201",
  "error_msg": "网关或目标服务未找到"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.02000500",
  "error_msg": "内部服务器错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
