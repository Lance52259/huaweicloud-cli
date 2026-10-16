# ShowAutoLaunchGroup

查询指定智能购买组的详细信息

- 云服务：CMS（CMS）
- 接口版本：v1
- 请求方式：`GET /v2/{{domain_id}}/auto-launch-groups/{{auto_launch_group_id}}`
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
```

## 请求示例

```bash
hcloud CMS ShowAutoLaunchGroup --cli-profile=profileName --auto_launch_group_id=value --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  auto_launch_group.name
    string    智能购买组名称
  auto_launch_group.type
    string    请求类型。枚举值
    request：一次性。仅在启动时交付实例集群，调度失败后不再重试。
    maintain：持续供应。在启动时尝试交付实例集群，并监控实时容量，未达到目标容量则尝试继续创建ECS实例
  auto_launch_group.status
    string    智能购买组的运行状态，枚举值
    SUBMITTED：已提交
    ACTIVE：运行中
    DELETING：删除中
    DELETED：已删除
  auto_launch_group.task_state
    string    智能购买组的任务状态，枚举值
    HANDLING：购买中
    FULFILLED：智能购买组已满配
    ERROR：智能购买组异常
  auto_launch_group.target_capacity
    integer    智能购买组目标容量.
    实例数量或者CPU个数，目标容量大于等于stable_capacity。竞价实例的容量为满配容量减去stable_capacity
  auto_launch_group.stable_capacity
    integer    按需实例目标容量
    目标容量指实例数量或CPU个数，必须小于等于target_capacity，智能购买组中可以没有按需实例
  auto_launch_group.current_capacity
    integer    当前已经购买成功的总算力
  auto_launch_group.current_stable_capacity
    integer    当前已经购买成功的按需算力
  auto_launch_group.excess_fulfilled_capacity_behavior
    string    超过目标容量或目标容量减少时的实例中断行为，枚举值
    terminate：释放
    noTermination：不释放
  auto_launch_group.instances_behavior_with_expiration
    string    请求到期时的实例中断行为，枚举值
    terminate：释放
    noTermination：不释放
  auto_launch_group.valid_since
    string    请求开始时间，格式为yyyy-MM-ddTHH:mm:ssZ
  auto_launch_group.valid_until
    string    请求结束时间，格式为yyyy-MM-ddTHH:mm:ssZ
  auto_launch_group.region_specs.[N].region_id
    string    区域ID
  auto_launch_group.region_specs.[N].expect_target_capacity
    integer    区域内期望的总算力容量
  auto_launch_group.region_specs.[N].expect_stable_capacity
    integer    区域内期望的稳定算力容量
  auto_launch_group.region_specs.[N].launch_template_config.launch_template.launch_template_id
    string    实例的启动模板ID，唯一标识一个启动模板
  auto_launch_group.region_specs.[N].launch_template_config.launch_template.version
    string    启动模板版本号
  auto_launch_group.region_specs.[N].launch_template_config.overrides.[N].availability_zone_id
    string    可用区ID
  auto_launch_group.region_specs.[N].launch_template_config.overrides.[N].flavor_id
    string    实例规格ID
  auto_launch_group.region_specs.[N].launch_template_config.overrides.[N].spot_price
    number    用户愿意为竞价实例每小时支付的最高价格
  auto_launch_group.region_specs.[N].launch_template_config.overrides.[N].priority
    integer    优先级。数值越小，优先级越高，优先购买。
    取值范围：0到Integer.MAX_VALUE
    默认值是Integer.MAX_VALUE
  auto_launch_group.region_specs.[N].launch_template_config.overrides.[N].weighted_capacity
    number    实例规格的权重。取值越高，单台实例满足计算力需求的能力越大，所需的实例数量越小。
    取值范围：大于0
    可以根据指定实例规格的计算力和集群单节点最低计算力得出权重值。
    假设单节点最低计算力为8vcpu、60GB，则8vcpu、60GB的实例规格权重可设置为1，16vcpu、120GB的实例规格权重可设置为2
  auto_launch_group.allocation_strategy
    string    实例分配策略，枚举值
    lowest_price：价格最低策略，智能购买组购买的所有实例的价格总和最低。
    prioritized：优先级策略，按照规格设定的优先级创建实例。
    capacity_optimized：容量最优化策略，智能购买组购买的实例按照大规格优先进行购买。
  auto_launch_group.spot_price
    number    用户愿意为竞价实例每小时支付的最高价格。如果overrides中没有提供价格，可以使用该价格。
  auto_launch_group.created_at
    string    智能购买组创建时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "auto_launch_group": {
    "allocation_strategy": "lowest_price",
    "created_at": "2022-11-03T15:58:13Z",
    "current_capacity": 10,
    "current_stable_capacity": 5,
    "excess_fulfilled_capacity_behavior": "terminate",
    "instances_behavior_with_expiration": "terminate",
    "name": "test",
    "region_specs": [
      {
        "expect_stable_capacity": 5,
        "expect_target_capacity": 10,
        "launch_template_config": {
          "launch_template": {
            "launch_template_id": "c516c350-7091-4490-9338-47ddb90360f2",
            "version": "1.0"
          },
          "overrides": [
            {
              "availability_zone_id": "az1",
              "flavor_id": "s3.large.2",
              "priority": 4,
              "spot_price": 2,
              "weighted_capacity": 6
            },
            {
              "availability_zone_id": "az2",
              "flavor_id": "s3.large.2",
              "priority": 4,
              "spot_price": 2,
              "weighted_capacity": 12
            }
          ]
        },
        "region_id": "region1"
      }
    ],
    "spot_price": 0.5,
    "stable_capacity": 5,
    "status": "ACTIVE",
    "target_capacity": 10,
    "task_state": "FULFILLED",
    "type": "maintain",
    "valid_since": "2022-11-04T15:58:13Z",
    "valid_until": "2022-11-06T15:58:13Z"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
