# ListSupportLinks

根据参数不同，可查询实时迁移、实时同步、实时灾备等可用链路信息。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/support-links`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - en-us：英文
    - zh-cn：中文
    
    **默认取值**：
    
    en-us
  --job_type
    required    string    query    **参数解释**：
    
    DRS任务场景类型，用于区分不同的数据复制场景。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - migration：实时迁移
    - sync：实时同步
    - cloudDataGuard：实时灾备
    - replay：录制回放
    - verify：校验任务
    - cdc：CDC任务
    
    **默认取值**：
    
    不涉及
  --limit
    optional    integer    query    **参数解释**：
    
    查询返回记录的数量限制，用于分页查询时控制每页返回的数据条数。
    
    **约束限制**：
    
    最大为2000。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    10
  --offset
    optional    integer    query    **参数解释**：
    
    偏移量，表示查询该偏移量后面的记录，用于分页查询。
    
    **约束限制**：
    
    最大为10000。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    0
```

## 请求示例

1. 执行 `hcloud DRS ListSupportLinks/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ListSupportLinks/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "job_type": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DRS ListSupportLinks/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].total_count
    integer    **参数解释**：
    
    列表中的项目总数，与分页无关。表示满足查询条件的记录总数量，用于分页计算。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  [N].support_links.[N].engine_type
    string    **参数解释**：
    
    DRS任务引擎类型，标识数据复制任务所使用的数据库引擎。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  [N].support_links.[N].net_type
    string    **参数解释**：
    
    任务使用的网络类型。
    
    **约束限制**：
    
    灾备场景不支持选择VPC网络。
    
    **取值范围**：
    
    - eip：公网网络
    - vpc：VPC网络
    - vpn：VPN、专线网络
    
    **默认取值**：
    
    不涉及
  [N].support_links.[N].task_modes.[N]
    array<string>    **参数解释**：
    
    可用链路支持的迁移模式列表，表示该链路支持的数据迁移执行方式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - FULL_TRANS：全量迁移
    - FULL_INCR_TRANS：全量+增量迁移
    - INCR_TRANS：增量迁移
    
    **默认取值**：
    
    不涉及
  [N].support_links.[N].job_direction
    string    **参数解释**：
    
    任务的迁移方向。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - up：入云，灾备场景时对应本云为备
    - down：出云，灾备场景时对应本云为主
    - non-dbs：自建
    
    **默认取值**：
    
    不涉及
  [N].support_links.[N].cluster_mode
    string    **参数解释**：
    
    云上数据库实例的部署模式，标识目标或源数据库实例在云上的集群架构类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - Single：单机模式
    - Ha：主备模式
    - Cluster：集群模式
    - Sharding：分片模式
    - Independent：GaussDB独立部署模式
    
    **默认取值**：
    
    不涉及
  [N].support_links.[N].job_instance_type
    string    **参数解释**：
    
    DRS迁移实例的部署类型，决定迁移任务所使用的实例架构。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - Single：单机
    - Ha：主备
    
    **默认取值**：
    
    不涉及
  [N].support_links.[N].is_support_bind_eip
    boolean    **参数解释**：
    
    是否支持绑定弹性公网IP（EIP），标识当前链路是否允许为迁移实例绑定弹性公网IP以实现公网通信。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：支持绑定EIP
    - false：不支持绑定EIP
    
    **默认取值**：
    
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "support_links": [
    {
      "cluster_mode": "Ha",
      "engine_type": "mysql",
      "is_support_bind_eip": false,
      "job_direction": "up",
      "net_type": "eip",
      "task_modes": [
        "FULL_INCR_TRANS",
        "INCR_TRANS"
      ]
    },
    {
      "cluster_mode": "Single",
      "engine_type": "mysql",
      "is_support_bind_eip": false,
      "job_direction": "up",
      "net_type": "eip",
      "task_modes": [
        "FULL_INCR_TRANS",
        "INCR_TRANS"
      ]
    },
    {
      "cluster_mode": "Cluster",
      "engine_type": "mysql",
      "is_support_bind_eip": false,
      "job_direction": "up",
      "net_type": "eip",
      "task_modes": [
        "FULL_INCR_TRANS",
        "INCR_TRANS"
      ]
    },
    {
      "cluster_mode": "Ha",
      "engine_type": "mysql",
      "is_support_bind_eip": false,
      "job_direction": "up",
      "net_type": "vpc",
      "task_modes": [
        "FULL_INCR_TRANS",
        "INCR_TRANS"
      ]
    },
    {
      "cluster_mode": "Single",
      "engine_type": "mysql",
      "is_support_bind_eip": false,
      "job_direction": "up",
      "net_type": "vpc",
      "task_modes": [
        "FULL_INCR_TRANS",
        "INCR_TRANS"
      ]
    },
    {
      "cluster_mode": "Cluster",
      "engine_type": "mysql",
      "is_support_bind_eip": false,
      "job_direction": "up",
      "net_type": "vpc",
      "task_modes": [
        "FULL_INCR_TRANS",
        "INCR_TRANS"
      ]
    },
    {
      "cluster_mode": "Ha",
      "engine_type": "mysql",
      "is_support_bind_eip": false,
      "job_direction": "up",
      "net_type": "vpn",
      "task_modes": [
        "FULL_INCR_TRANS",
        "INCR_TRANS"
      ]
    },
    {
      "cluster_mode": "Single",
      "engine_type": "mysql",
      "is_support_bind_eip": false,
      "job_direction": "up",
      "net_type": "vpn",
      "task_modes": [
        "FULL_INCR_TRANS",
        "INCR_TRANS"
      ]
    },
    {
      "cluster_mode": "Cluster",
      "engine_type": "mysql",
      "is_support_bind_eip": false,
      "job_direction": "up",
      "net_type": "vpn",
      "task_modes": [
        "FULL_INCR_TRANS",
        "INCR_TRANS"
      ]
    },
    {
      "cluster_mode": "Sharding",
      "engine_type": "mongodb",
      "is_support_bind_eip": false,
      "job_direction": "down",
      "net_type": "vpc",
      "task_modes": [
        "INCR_TRANS"
      ]
    }
  ],
  "total_count": 1367
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000009",
  "error_msg": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
