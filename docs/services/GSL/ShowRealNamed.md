# ShowRealNamed

实时查询SIM卡实名认证信息，接口仅支持查询中国大陆运营商卡片的实名认证信息。

- 云服务：GSL（GSL）
- 接口版本：v3
- 请求方式：`GET /v1/sim-cards/{{sim_card_id}}/real-named`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --sim_card_id
    required    integer    path    SIM卡标识，如果SIM卡标识传0则表示需要根据iccid处理。可通过[查询SIM卡列表接口](https://support.huaweicloud.com/api-ocgsl/gsl_07_0008.html)获取
  --iccid
    optional    string    query    iccid，传入的sim_card_id为0,则根据iccid进行处理
```

## 请求示例

```bash
hcloud GSL ShowRealNamed --cli-profile=profileName --sim_card_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  iccid
    string    ICCID
  real_named
    boolean    是否已实名认证: true表示是，false表示否。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "iccid": "898600xxxxxxxxxxxxxx",
  "real_named": false
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "GSL.00010004",
  "error_msg": "参数异常"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "GSL.00010003",
  "error_msg": "系统繁忙，请稍后重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
