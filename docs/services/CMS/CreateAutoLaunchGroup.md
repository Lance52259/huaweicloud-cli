# CreateAutoLaunchGroup

创建智能购买组

- 云服务：CMS（CMS）
- 接口版本：v1
- 请求方式：`POST /v2/{{domain_id}}/auto-launch-groups`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    租户域ID
  --name
    required    string    body    智能购买组名称。
    取值范围：1-64个字符，只能包含中文、字母、数字、下划线和中划线。
  --region_specs.[N].expect_stable_capacity
    required    integer    body    区域内期望的稳定算力容量
  --region_specs.[N].expect_target_capacity
    required    integer    body    区域内期望的总算力容量
  --region_specs.[N].launch_template_config.launch_template.launch_template_id
    required    string    body    实例的启动模板ID，唯一标识一个启动模板
  --region_specs.[N].launch_template_config.launch_template.version
    required    string    body    启动模板版本号
  --region_specs.[N].launch_template_config.overrides.[N].availability_zone_id
    required    string    body    可用区ID
  --region_specs.[N].launch_template_config.overrides.[N].flavor_id
    required    string    body    实例规格ID
  --region_specs.[N].region_id
    required    string    body    区域ID
  --target_capacity
    required    integer    body    智能购买组目标容量。
    实例数量或者CPU个数目标容量大于等于stable_capacity。竞价实例的容量为满配容量减去stable_capacity。
  --allocation_strategy
    optional    string    body    实例分配策略，枚举值
    lowest_price：价格最低策略，智能购买组购买的所有实例的价格总和最低。
    prioritized：优先级策略，按照规格设定的优先级创建实例。 
    capacity_optimized：容量最优化策略，智能购买组购买的实例按照大规格优先进行购买。
    默认值：lowest_price
  --dry_run
    optional    boolean    body    创建智能购买组参数核查
    true：发送检查请求，不会创建智能购买组。检查项包括是否填写了必需参数、请求格式等。
    如果检查不通过，则返回对应错误。
    如果检查通过，则返回202状态码。
    false：发送正常请求，通过检查后并且执行创建智能购买组请求。
  --excess_fulfilled_capacity_behavior
    optional    string    body    超过目标容量或目标容量减少时的实例中断行为，枚举值
    terminate：释放
    noTermination：不释放
    默认值：terminate
  --guarantee_plan_id
    optional    string    body    算力保障计划ID
  --instances_behavior_with_expiration
    optional    string    body    请求到期正在的实例中断行为，枚举值
    terminate：释放
    noTermination：不释放
    默认值：terminate
  --region_specs.[N].launch_template_config.overrides.[N].priority
    optional    integer    body    优先级。数值越小，优先级越高，优先购买。
    取值范围：0到Integer.MAX_VALUE
    默认值是Integer.MAX_VALUE
  --region_specs.[N].launch_template_config.overrides.[N].spot_price
    optional    number    body    用户愿意为竞价实例每小时支付的最高价格
  --region_specs.[N].launch_template_config.overrides.[N].weighted_capacity
    optional    number    body    实例规格的权重。取值越高，单台实例满足计算力需求的能力越大，所需的实例数量越小。
    取值范围：大于0
    可以根据指定实例规格的计算力和集群单节点最低计算力得出权重值。
    假设单节点最低计算力为8vcpu、60GB，则8vcpu、60GB的实例规格权重可设置为1，16vcpu、120GB的实例规格权重可设置为2
  --spot_price
    optional    number    body    用户愿意为竞价实例每小时支付的最高价格。如果overrides中没有提供价格，可以使用该价格
  --stable_capacity
    optional    integer    body    按需实例目标容量。
    目标容量指实例数量或CPU个数，必须小于等于target_capacity，智能购买组中可以没有按需实例。
  --supply_option
    optional    string    body    资源供给中规格选择策略：枚举值
    singlation：选择一种规格供给
    multiple：组合多种规格供给
    默认值：multiple
  --type
    optional    string    body    请求类型，枚举值
    request：一次性。仅在启动时交付实例集群，调度失败后不再重试。
    maintain：持续供应。在启动时尝试交付实例集群，并监控实时容量，未达到目标容量则尝试继续创建ECS实例。
    默认值：maintain
  --valid_since
    optional    string    body    请求开始时间，和valid_until共同确定有效时段。
    按照ISO8601标准表示，并使用UTC +0时间，格式为yyyy-MM-ddTHH:mm:ssZ。
    默认值：立即生效
  --valid_until
    optional    string    body    请求结束时间，和valid_since共同确定有效时段。
    按照ISO8601标准表示，并使用UTC +0时间，格式为yyyy-MM-ddTHH:mm:ssZ。
    默认值：无限期
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CMS CreateAutoLaunchGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CMS CreateAutoLaunchGroup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "allocation_strategy": "lowest_price",
    "dry_run": true,
    "excess_fulfilled_capacity_behavior": "terminate",
    "guarantee_plan_id": "string",
    "instances_behavior_with_expiration": "terminate",
    "name": "string",
    "region_specs": [
      {
        "expect_stable_capacity": 0,
        "expect_target_capacity": 0,
        "launch_template_config": {
          "launch_template": {
            "launch_template_id": "string",
            "version": "string"
          },
          "overrides": [
            {
              "availability_zone_id": "string",
              "flavor_id": "string",
              "priority": 0,
              "spot_price": 0,
              "weighted_capacity": 0
            }
          ]
        },
        "region_id": "string"
      }
    ],
    "spot_price": 0,
    "stable_capacity": 0,
    "supply_option": "singlation",
    "target_capacity": 20,
    "type": "request或者maintain",
    "valid_since": "string",
    "valid_until": "string"
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CMS CreateAutoLaunchGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  auto_launch_group_id
    string    创建好的智能购买组
  error_code
    integer    错误码。
    请求失败时，响应体中包含错误。
    请求成功时，不在响应消息体中包含错误码。
  error_msg
    string    错误描述
    请求失败时，响应体中包含错误
    请求成功时，不在响应消息体中包含错误描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "auto_launch_group_id": "c516c350-7091-4490-9338-47ddb90360f2"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
