# SetChargeModes

设置用户计费模式。
- 单租户调用频率：10次/min

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`PUT /v1.0/cdn/charge/charge-modes`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --charge_mode
    required    string    body    **参数解释：**
    计费模式
    **约束限制：**
    v2及以上客户支持bw（带宽）计费模式
    **取值范围：**
    - flux：流量
    - bw：带宽
    **默认取值：**
    不涉及
  --product_type
    required    string    body    **参数解释：**
    产品模式
    **约束限制：**
    不涉及
    **取值范围：**
    base：基础加速
    **默认取值：**
    不涉及
  --service_area
    required    string    body    **参数解释：**
    服务范围
    **约束限制：**
    不涉及
    **取值范围：**
    mainland_china：中国大陆
    **默认取值：**
    不涉及
```

## 请求示例

```bash
hcloud CDN SetChargeModes/v2 --cli-profile=profileName --charge_mode=value --product_type=value --service_area=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  charge_mode
    string    **参数解释：**
    账号的计费模式
    **取值范围：**
    - flux：流量
    - bw：带宽
  create_time
    integer    **参数解释：**
    创建时间
    **取值范围：**
    不涉及
  effective_time
    integer    **参数解释：**
    该模式生效时间
    **取值范围：**
    不涉及
  product_type
    string    **参数解释：**
    加速类型
    **取值范围：**
    base：基础加速
  service_area
    string    **参数解释：**
    该模式的区域
    **取值范围：**
    mainland_china：中国大陆
  status
    string    **参数解释：**
    状态
    > 首次开通状态为active（已生效）,之后修改为upcoming（待生效）
    
    **取值范围：**
    - active：已生效
    - upcoming：待生效
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "charge_mode": "bw",
  "create_time": "1664596800000",
  "effective_time": "1666238400000",
  "product_type": "base",
  "service_area": "mainland_china",
  "status": "upcoming"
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
