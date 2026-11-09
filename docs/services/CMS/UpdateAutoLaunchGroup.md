# UpdateAutoLaunchGroup

更新指定智能购买组信息

- 云服务：CMS（CMS）
- 接口版本：v1
- 请求方式：`PUT /v2/{{domain_id}}/auto-launch-groups/{{auto_launch_group_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CMS UpdateAutoLaunchGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CMS UpdateAutoLaunchGroup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "excess_fulfilled_capacity_behavior": "terminate",
    "guarantee_plan_id": "string",
    "instances_behavior_with_expiration": "terminate",
    "name": "string",
    "spot_price": 0,
    "stable_capacity": 0,
    "target_capacity": 0
  },
  "path": {
    "auto_launch_group_id": "value",
    "domain_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CMS UpdateAutoLaunchGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
