# ShowSubscriptionResources

获取订阅资源信息

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/subscription/resource`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --sku
    required    string    query    **参数解释**:
    SKU信息
    - FLOW_DATA_BANDWIDTH 数据流量带宽
    - CSS_CAPACITY CSS 存储容量
    - PAIMON_CAPACITY Paimon 存储容量
    - OBS_CAPACITY OBS 存储容量
    - JOB_CAPACITY 作业处理容量
    - AD_HOC_COUNT 即席查询次数
    
    **约束限制**
    不涉及
    **取值范围**:
    - FLOW_DATA_BANDWIDTH
    - CSS_CAPACITY
    - PAIMON_CAPACITY
    - OBS_CAPACITY
    - JOB_CAPACITY
    - AD_HOC_COUNT
    
    **默认值**
    不涉及
```

## 请求示例

```bash
hcloud SecMaster ShowSubscriptionResources/v2 --cli-profile=profileName --project_id=value --workspace_id=value --sku=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  project_id
    string    项目ID
  sku
    string    **参数解释**:
    sku类型
    - FLOW_DATA_BANDWIDTH 数据带宽
    - CSS_CAPACITY 索引集群容量
    - PAIMON_CAPACITY 数据库容量
    - OBS_CAPACITY 对象存储容量
    - JOB_CAPACITY 作业容量
    - AD_HOC_COUNT 即席查询数量
    
    **约束限制**
    不涉及
    **取值范围**:
    - FLOW_DATA_BANDWIDTH
    - CSS_CAPACITY
    - PAIMON_CAPACITY
    - OBS_CAPACITY
    - JOB_CAPACITY
    - AD_HOC_COUNT
    
    **默认值**
    不涉及
  upper_limit
    number    资源上限值
  unit
    string    配额单位（如 GB、条、分片等）
  step
    number    配额步长
  used_amount
    number    已使用的资源数量
  unused_amount
    number    剩余可用的资源数量
  version
    integer    版本号
  create_time
    integer    毫秒时间戳
  update_time
    integer    毫秒时间戳
  index_storage_upper_limit
    integer    索引存储上限
  index_shards_upper_limit
    integer    索引分片上限
  index_shards_unused
    integer    剩余可用索引分片数量
  partitions_unused
    integer    剩余可用分区数量
  partition_upper_limit
    integer    分区上限
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": 0,
  "index_shards_unused": 58,
  "index_shards_upper_limit": 100,
  "index_storage_upper_limit": 120,
  "partition_upper_limit": 100,
  "partitions_unused": 79,
  "project_id": "c796dfc5f1644915ae072b7642a2cd93",
  "sku": "FLOW_DATA_BANDWIDTH",
  "step": 0.1,
  "unit": "MB",
  "unused_amount": 44.5,
  "update_time": 0,
  "upper_limit": 50,
  "used_amount": 5.5,
  "version": 1200
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
