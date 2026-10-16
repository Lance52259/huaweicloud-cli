# SetNetworkSwitchPolicy

SIM卡设置网络切换策略，接口仅支持三网卡调用。

- 云服务：GSL（GSL）
- 接口版本：v3
- 请求方式：`POST /v1/sim-cards/{{sim_card_id}}/network-switch-policy/set`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --sim_card_id
    required    integer    path    SIM卡标识
  --network_switch_policy_id
    required    integer    body    网络切换策略标识
  --cid
    optional    string    body    容器ID
```

## 请求示例

```bash
hcloud GSL SetNetworkSwitchPolicy --cli-profile=profileName --sim_card_id=1 --network_switch_policy_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  work_order_id
    integer    业务受理单号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "work_order_id": 1000001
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
