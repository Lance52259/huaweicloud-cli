# AddNetworkSwitchPolicy

新增网络切换策略

- 云服务：GSL（GSL）
- 接口版本：v3
- 请求方式：`POST /v1/network-switch-policies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --version
    required    integer    body    版本枚举1-SDK版 2-无SDK版
  --auto_switch
    optional    boolean    body    自动切卡是否开启,true:开启,false:不开启
  --blacklist
    optional    integer    body    黑名单，只支持单个运营商
  --connect_ip
    optional    string    body    连接延时切换策略，连接延时时需要ping的ip地址
  --least_preferred_carrier
    optional    integer    body    最不优选运营商,1:移动、2:电信、3:联通
  --optimal_signal
    optional    boolean    body    最优信号选取策略是否开启,true:开启,false:不开启
  --policy_name
    optional    string    body    策略名称
  --preferred_carrier
    optional    integer    body    最优选运营商,1:移动、2:电信、3:联通、4:上次使用的运营商
  --switch_order
    optional    string    body    切卡顺序，运营商以英文逗号分隔
  --weak_signal_switch
    optional    boolean    body    弱信号切换策略是否开启,true:开启,false:不开启
```

## 请求示例

1. 执行 `hcloud GSL AddNetworkSwitchPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GSL AddNetworkSwitchPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "auto_switch": true,
    "blacklist": 1,
    "connect_ip": "value",
    "least_preferred_carrier": 1,
    "optimal_signal": true,
    "policy_name": "value",
    "preferred_carrier": 1,
    "switch_order": "value",
    "version": 1,
    "weak_signal_switch": true
  }
}
```

```bash
hcloud GSL AddNetworkSwitchPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
true
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "GSL.00010001",
  "error_msg": "参数异常"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "GSL.00010002",
  "error_msg": "请求的内容不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "GSL.00010004",
  "error_msg": "系统繁忙，请稍后重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
