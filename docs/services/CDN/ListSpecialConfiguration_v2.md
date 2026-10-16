# ListSpecialConfiguration

查询加速域名的特殊配置，当前支持查询备忘录信息。
- 单租户调用频率：15次/s。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1.0/cdn/configuration/special-configurations`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_name
    required    string    query    **参数解释：**
    加速域名
    
    **约束限制：**
    仅支持查询已经在CDN添加成功的域名
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --page_number
    optional    integer    query    **参数解释：**
    查询的页码
    **约束限制：**
    不涉及
    **取值范围：**
    1-65535
    **默认取值：**
    1
  --page_size
    optional    integer    query    **参数解释：**
    每页加速域名的数量
    **约束限制：**
    不涉及
    **取值范围：**
    1-10000
    **默认取值：**
    30
```

## 请求示例

```bash
hcloud CDN ListSpecialConfiguration/v2 --cli-profile=profileName --domain_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "specialConfigurations": [
    {
      "create_time": 1735660800000,
      "note": "备忘录"
    }
  ],
  "total": 1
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
