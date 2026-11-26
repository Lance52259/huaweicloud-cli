# ShowAutoScalingPolicy

查询自动变配。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/auto-scaling/policy`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
```

## 请求示例

```bash
hcloud GaussDB ShowAutoScalingPolicy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  enlarge_threshold
    integer    扩容阈值（百分比数值），指CPU平均使用率。
  id
    string    自动变配策略ID。
  instance_id
    string    实例ID。
  instance_name
    string    实例名称。
  max_flavor
    string    扩容规格上限。
  max_read_only_count
    integer    只读节点数量上限。
  min_flavor
    string    缩容规格下限。
  min_read_only_count
    integer    只读节点数量下限。
  monitor_cycle
    integer    监测周期（单位：秒）。
    在整个观测窗口期内，若CPU平均使用率大于等于设定值，则在观测窗口结束后，进行扩容。
  read_only_weight
    integer    只读节点读写分离权重。
  reduce_enabled
    boolean    自动回缩开关状态。
    
    取值：
    
    - true：已开启
    - false：已关闭
  reduce_threshold
    integer    **参数解释**：
    
    自动回缩的CPU平均使用率阈值（百分比数值）。
    
    **取值范围**：
    
    10-30。
  scaling_strategy
    string    -
  scaling_strategy.flavor_switch
    string    扩缩规格开关。
    - ON：开启。
    - OFF：关闭。
  scaling_strategy.read_only_switch
    string    增删只读节点开关。
    - ON：开启。
    - OFF：关闭。
  silence_cycle
    integer    静默周期（单位：秒）。
    两次自动扩容或自动回缩的最小间隔时间。
  silence_start_at
    string    静默期开始时间（上一次变更结束时间）。
    
    格式为"yyyy-mm-ddThh:mm:ssZ"。 其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  status
    string    自动变配开关状态。
    
    取值：
    
    - ON：已开启
    - OFF：已关闭
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enlarge_threshold": 0,
  "id": "string",
  "instance_id": "string",
  "instance_name": "string",
  "max_flavor": "string",
  "max_read_only_count": 0,
  "min_flavor": "string",
  "min_read_only_count": 0,
  "monitor_cycle": 0,
  "read_only_weight": 0,
  "reduce_enabled": true,
  "reduce_threshold": 0,
  "scaling_strategy": {
    "flavor_switch": "string",
    "read_only_switch": "string"
  },
  "silence_cycle": 0,
  "silence_start_at": "string",
  "status": "ON"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
