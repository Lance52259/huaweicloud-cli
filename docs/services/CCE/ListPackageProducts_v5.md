# ListPackageProducts

查询套餐包列表

- 云服务：CCE（CCE）
- 接口版本：v5
- 请求方式：`GET /v5/package-products`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --locale
    optional    string    query    **参数解释**：
    参数表示用户的语言/所在区域。根据 locale 参数，系统会返回适合该语言/区域的套餐包名称。
    **约束限制：**
    不涉及
    **取值范围**：
    - zh-cn: 显示中文名称，例如：“Autopilot 通用型 1,000 核时CPU月包”
    - en-us: 显示英文名称，例如：“Autopilot General Computing 1,000 vCPU-hours CPU monthly package”
    
    **默认取值：**
    zh-cn
```

## 请求示例

```bash
hcloud CCE ListPackageProducts/v5 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  package_products.[N].product_name
    string    套餐包名称。
  package_products.[N].resource_spec_code
    string    套餐包规格。
  package_products.[N].period_type
    string    周期类型，如month（表示月包）、year（表示年包）。
  package_products.[N].instance_type
    string    实例类型，如general-computing。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "package_products": [
    {
      "instance_type": "general-computing",
      "period_type": "month",
      "product_name": "Autopilot 通用型 1,000 核时CPU月包",
      "resource_spec_code": "autopilot.default.cpu.1000vCPU-hour.monthly"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
