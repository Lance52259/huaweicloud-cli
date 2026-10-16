# ListLinks

根据参数不同，可查询实时迁移、实时同步、实时灾备等可用链路信息。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/links`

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
    - replay：流量回放
    
    **默认取值**：
    
    不涉及
  --limit
    optional    integer    query    **参数解释**：
    
    查询返回记录的数量限制，用于分页查询时控制每页返回的数据条数。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --offset
    optional    integer    query    **参数解释**：
    
    偏移量，表示查询该偏移量后面的记录，用于分页查询。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    0
```

## 请求示例

1. 执行 `hcloud DRS ListLinks/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ListLinks/v5 --skeleton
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
hcloud DRS ListLinks/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_links.[N].job_type
    string    **参数解释**：
    
    DRS任务场景类型，用于区分不同的数据复制场景。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - migration：实时迁移
    - sync：实时同步
    - cloudDataGuard：实时灾备
    
    **默认取值**：
    
    不涉及
  job_links.[N].engine_type
    string    **参数解释**：
    
    DRS任务引擎类型，标识数据复制任务所使用的数据库引擎组合。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - oracle-to-gaussdbv5：Oracle同步到GaussDB分布式版，实时同步场景使用
    - redis-to-gaussredis：Redis迁移到GeminiDB Redis，实时迁移场景使用
    - rediscluster-to-gaussredis：Redis集群迁移到GeminiDB Redis，实时迁移场景使用
    
    **默认取值**：
    
    不涉及
  job_links.[N].source_endpoint_type
    string    **参数解释**：
    
    源数据库实例类型，标识源数据库的部署方式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - offline：自建数据库
    - ecs：华为云ECS自建数据库
    - cloud：华为云数据库
    
    **默认取值**：
    
    不涉及
  job_links.[N].target_endpoint_type
    string    **参数解释**：
    
    目标数据库实例类型，标识目标数据库的部署方式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - offline：自建数据库
    - ecs：华为云ECS自建数据库
    - cloud：华为云数据库
    
    **默认取值**：
    
    不涉及
  job_links.[N].job_direction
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
  job_links.[N].net_type
    string    **参数解释**：
    
    任务使用的网络类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - eip：公网网络
    - vpc：VPC网络，灾备场景不支持选择VPC网络
    - vpn：VPN、专线网络
    
    **默认取值**：
    
    不涉及
  job_links.[N].task_types.[N]
    array<string>    **参数解释**：
    
    可用链路支持的迁移模式列表，表示该链路支持的数据迁移执行方式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  job_links.[N].cluster_modes.[N]
    array<string>    **参数解释**：
    
    可用链路支持的引擎实例模式列表，表示该链路支持的数据库部署架构类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  job_links.[N].description
    string    **参数解释**：
    
    链路的描述信息，用于说明该链路的适用场景或功能特点。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  total_count
    integer    **参数解释**：
    
    可用链路总条数，表示满足查询条件的链路记录总数量。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_links": [
    {
      "cluster_modes": [
        "Independent",
        "Combined"
      ],
      "engine_type": "oracle-to-gaussdbv5",
      "job_direction": "up",
      "job_type": "sync",
      "net_type": "eip",
      "source_endpoint_type": "offline",
      "target_endpoint_type": "cloud",
      "task_types": [
        "FULL_INCR_TRANS",
        "FULL_TRANS",
        "INCR_TRANS"
      ]
    },
    {
      "cluster_modes": [
        "Independent",
        "Combined"
      ],
      "engine_type": "oracle-to-gaussdbv5",
      "job_direction": "up",
      "job_type": "sync",
      "net_type": "vpn",
      "source_endpoint_type": "offline",
      "target_endpoint_type": "cloud",
      "task_types": [
        "FULL_INCR_TRANS",
        "FULL_TRANS",
        "INCR_TRANS"
      ]
    }
  ],
  "total_count": 2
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
