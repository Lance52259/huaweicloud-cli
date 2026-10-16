# UpdateAutoScalingPolicy

设置自动变配。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/auto-scaling/policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --instance_id
    required    string    path    实例ID，严格匹配UUID规则。
  --scaling_strategy.flavor_switch
    required    string    body    扩缩规格开关。
    - ON：开启。
    - OFF：关闭。
  --scaling_strategy.read_only_switch
    required    string    body    增删只读节点开关。自动增删只读节点功能需要先[开启数据库代理](https://support.huaweicloud.com/api-taurusdb/CreateGaussMySqlProxy.html)，且只能有一个代理。
    - ON：开启。
    - OFF：关闭。
  --status
    required    string    body    自动变配开关状态。
    
    取值：
    
    - ON：开启。
    - OFF：关闭。
  --enlarge_threshold
    optional    integer    body    CPU平均使用率（百分比数值）。
    
    取值范围：50-100。
    
    status为ON时必填。
  --max_flavor
    optional    string    body    扩容规格上限。开启扩缩规格时必填。
  --max_read_only_count
    optional    integer    body    只读节点数量上限。开启增删只读节点时必填。
  --monitor_cycle
    optional    integer    body    监测周期（单位：秒）。
    在整个观测窗口期内，若CPU平均使用率大于等于设定值，则在观测窗口结束后，进行扩容。
    
    取值范围：300、600、900、1800。
    
    status为ON时必填。
  --read_only_weight
    optional    integer    body    只读节点读写分离权重。开启增删只读节点时必填。
  --reduce_enabled
    optional    boolean    body    是否开启自动回缩。开启自动变配时必填。
    - true：是。
    - false：否。
  --reduce_threshold
    optional    integer    body    **参数解释**：
    
    自动回缩的CPU平均使用率阈值（百分比数值）。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    10-30。
    
    **默认取值**：
    
    不涉及。
  --silence_cycle
    optional    integer    body    静默周期（单位：秒）。
    两次自动扩容或自动回缩的最小间隔时间。
    
    取值范围：300、600、1800、3600、7200、10800、86400、604800。
    
    status为ON时必填。
```

## 请求示例

1. 执行 `hcloud GaussDB UpdateAutoScalingPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB UpdateAutoScalingPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "enlarge_threshold": 1,
    "max_flavor": "value",
    "max_read_only_count": 1,
    "monitor_cycle": 1,
    "read_only_weight": 1,
    "reduce_enabled": true,
    "reduce_threshold": 1,
    "scaling_strategy": {
      "flavor_switch": "value",
      "read_only_switch": "value"
    },
    "silence_cycle": 1,
    "status": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB UpdateAutoScalingPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_id
    string    实例ID。
  instance_name
    string    实例名称。
  switch_status.scaling_switch
    string    自动变配开关状态。
    
    取值：
    
    - ON：开启。
    - OFF：关闭。
  switch_status.flavor_switch
    string    扩缩规格开关状态。
    
    取值：
    
    - ON：开启。
    - OFF：关闭。
  switch_status.read_only_switch
    string    增删只读节点开关状态。
    
    取值：
    
    - ON：开启。
    - OFF：关闭。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_id": "61a4ea66210545909d74a05c27a7179ein07",
  "instance_name": "gauss-test-1",
  "switch_status": {
    "flavor_switch": "ON",
    "read_only_switch": "ON",
    "scaling_switch": "ON"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
