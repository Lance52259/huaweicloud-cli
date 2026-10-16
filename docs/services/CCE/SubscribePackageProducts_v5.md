# SubscribePackageProducts

订购套餐包

- 云服务：CCE（CCE）
- 接口版本：v5
- 请求方式：`POST /v5/package-products/subscribe`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --package_products.[N].resource_spec_code
    required    string    body    **参数解释：**
    套餐包规格，通过套餐包列表接口获取。
    **约束限制：**
    不涉及
    **取值范围：**
    只支持通过套餐包列表接口获取的套餐包规格。
    **默认取值：**
    不涉及
  --package_products.[N].subscription_num
    required    integer    body    **参数解释：**
    套餐包订购数量。
    **约束限制：**
    不涉及
    **取值范围：**
    [1-10]
    **默认取值：**
    0
```

## 请求示例

```bash
hcloud CCE SubscribePackageProducts/v5 --cli-profile=profileName --package_products.[N].resource_spec_code=value --package_products.[N].subscription_num=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  order_id
    string    订购套餐包生成的订单号。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "order_id": "CS2507151708JQ6QD"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
