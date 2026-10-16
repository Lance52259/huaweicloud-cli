# UpdateAutoLaunchGroup

更新指定智能购买组信息

- 云服务：CMS（CMS）
- 接口版本：v1
- 请求方式：`PUT /v2/{{domain_id}}/auto-launch-groups/{{auto_launch_group_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --auto_launch_group_id
    required    string    path    智能购买组ID
  --domain_id
    required    string    path    租户域ID
  --excess_fulfilled_capacity_behavior
    optional    string    body    超过目标容量或目标容量减少时的实例中断行为，枚举值
    terminate：释放
    noTermination：不释放
    默认值：terminate
  --guarantee_plan_id
    optional    string    body    算力保障计划ID
  --instances_behavior_with_expiration
    optional    string    body    请求到期时正在运行实例的中断行为，枚举值
    terminate：释放
    noTermination：不释放
    默认值：terminate
  --name
    optional    string    body    智能购买组名称。
    取值范围：1-64个字符，只能包含中文、字母、数字、下划线和中划线
  --spot_price
    optional    number    body    用户愿意为竞价实例每小时支付的最高价格。如果overrides中没有提供价格，可以使用该价格
  --stable_capacity
    optional    integer    body    按需实例目标容量。
    目标容量指实例数量或CPU个数，必须小于等于target_capacity，智能购买组中可以没有按需实例。
  --target_capacity
    optional    integer    body    智能购买组目标容量。
    实例数量或者CPU个数，目标容量大于等于stable_capacity。竞价实例的容量为满配容量减去stable_capacity。
```

## 请求示例

1. 执行 `hcloud CMS UpdateAutoLaunchGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CMS UpdateAutoLaunchGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "excess_fulfilled_capacity_behavior": "value",
    "guarantee_plan_id": "value",
    "instances_behavior_with_expiration": "value",
    "name": "value",
    "spot_price": 1,
    "stable_capacity": 1,
    "target_capacity": 1
  },
  "path": {
    "auto_launch_group_id": "value",
    "domain_id": "value"
  }
}
```

```bash
hcloud CMS UpdateAutoLaunchGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    integer    错误码
    请求失败时，响应体中包含错误码
    请求成功时，不在响应消息体中包含错误码
  error_msg
    string    错误描述
    请求失败时，响应体中包含错误描述
    请求成功时，不在响应消息体中包含错误描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
