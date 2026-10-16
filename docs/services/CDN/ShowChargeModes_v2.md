# ShowChargeModes

查询用户计费模式。
- 单租户调用频率：5次/s。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1.0/cdn/charge/charge-modes`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --product_type
    required    string    query    **参数解释：**
    加速类型
    **约束限制：**
    不涉及
    **取值范围：**
    - base：基础加速
    **默认取值：**
    不涉及
  --service_area
    optional    string    query    **参数解释：**
    服务范围
    **约束限制：**
    不涉及
    **取值范围：**
    - mainland_china：中国大陆
    - outside_mainland_china：中国大陆境外
    **默认取值：**
    mainland_china：中国大陆
  --status
    optional    string    query    **参数解释：**
    查询计费模式状态
    **约束限制：**
    不涉及
    **取值范围：**
    - active：已生效
    - upcoming：待生效
    **默认取值：**
    active：已生效
```

## 请求示例

```bash
hcloud CDN ShowChargeModes/v2 --cli-profile=profileName --product_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    array    **参数解释：**
    计费模式查询结果
    **取值范围：**
    不涉及
  result.{*}
    object    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "{*}": {}
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": {
    "error_code": "CDN.0001",
    "error_msg": "Parameter error."
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
