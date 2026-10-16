# ListNetworkSwitchPolicies

查询策略列表

- 云服务：GSL（GSL）
- 接口版本：v3
- 请求方式：`GET /v1/network-switch-policies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    分页查询时每页显示的记录数，默认值为10，取值范围为10-500的整数
  --offset
    optional    integer    query    分页查询时的页码数，默认值为1，取值范围为1-1000000的整数
  --policy_name
    optional    string    query    策略名称
  --version
    optional    integer    query    三网卡版本信息
```

## 请求示例

1. 执行 `hcloud GSL ListNetworkSwitchPolicies --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GSL ListNetworkSwitchPolicies --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "policy_name": "value",
    "version": 1
  }
}
```

```bash
hcloud GSL ListNetworkSwitchPolicies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  limit
    integer    每页的记录数
  offset
    integer    页码，最小值是1，最大值为1000000。默认值是1.
  count
    integer    记录总数
  network_switch_policy_list.[N].id
    integer    策略主键id
  network_switch_policy_list.[N].policy_name
    string    策略名称
  network_switch_policy_list.[N].preferred_carrier
    integer    最优选运营商,1:移动、2:电信、3:联通、4:上次使用的运营商
  network_switch_policy_list.[N].least_preferred_carrier
    integer    最不优选运营商,1:移动、2:电信、3:联通
  network_switch_policy_list.[N].optimal_signal
    boolean    最优信号选取策略是否开启,true:开启,false:不开启
  network_switch_policy_list.[N].auto_switch
    boolean    自动切卡是否开启,true:开启,false:不开启
  network_switch_policy_list.[N].weak_signal_switch
    boolean    弱信号切换策略是否开启,true:开启,false:不开启
  network_switch_policy_list.[N].connect_ip
    string    连接延时切换策略，连接延时时需要ping的ip地址
  network_switch_policy_list.[N].create_time
    string    创建时间
  network_switch_policy_list.[N].modify_time
    string    修改时间
  network_switch_policy_list.[N].status
    integer    状态,1:启用、0:禁用
  network_switch_policy_list.[N].type
    integer    策略类型,0:系统策略,1:私有策略
  network_switch_policy_list.[N].used
    boolean    策略是否已被使用过，即是否已被执行过策略切换，false：未被使用过，true：已被使用过
  network_switch_policy_list.[N].version
    integer    版本枚举1-SDK版 2-无SDK版
  network_switch_policy_list.[N].switch_order
    string    切卡顺序，运营商以英文逗号分隔
  network_switch_policy_list.[N].blacklist
    integer    黑名单，只支持单个运营商
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "limit": 0,
  "network_switch_policy_list": [
    {
      "auto_switch": true,
      "blacklist": 1,
      "connect_ip": "www.baidu.com",
      "create_time": "2020-05-28T11:31:29.740Z",
      "id": 898768888789,
      "least_preferred_carrier": 2,
      "modify_time": "2020-05-28T11:31:29.740Z",
      "optimal_signal": true,
      "policy_name": "优选移动策略",
      "preferred_carrier": 1,
      "status": 0,
      "switch_order": "1,2,3",
      "type": 0,
      "used": true,
      "version": 1,
      "weak_signal_switch": true
    }
  ],
  "offset": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "GSL.00010004",
  "message": "参数异常"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "code": "GSL.00010003",
  "message": "系统繁忙，请稍后重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
