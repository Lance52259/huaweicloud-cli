# ShowSpecialUser

查询CDN特殊用户。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1.0/cdn/statistics/special-user`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud CDN ShowSpecialUser/v2 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bhc": 0,
  "c": 0,
  "ces_report_site": 0,
  "cy": 0,
  "exp5": 1,
  "exp_agy": 0,
  "float": 0,
  "flux_metric": 1024,
  "h6": 0,
  "is_month_m5": 1,
  "is_show_up_bw": 1,
  "m1": 1,
  "metric": 1000,
  "pi": 0,
  "sc": 0,
  "status": 0
}
```
### 错误响应示例（HTTP default）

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
