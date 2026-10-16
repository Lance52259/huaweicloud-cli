# ListSaleCycles

查询可购买的销售周期

- 云服务：CloudPond（CloudPond）
- 接口版本：v2
- 请求方式：`GET /v2/{{domain_id}}/sale-cycles`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    path中租户的账号ID
  --zone_code
    optional    string    query    地区编码
```

## 请求示例

```bash
hcloud CloudPond ListSaleCycles/v2 --cli-profile=profileName --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  sale_cycles
    array    -
  sale_cycles.pay_mode
    string    -
  sale_cycles.period_num
    array    销售周期取值
  sale_cycles.period_type
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "sale_cycles": [
    {
      "pay_mode": "FULL",
      "period_num": [
        0
      ],
      "period_type": "year"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
