# ShowMonitorData

获取任务监控数据。
- Cassandra灾备不支持。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/jobs/{{job_id}}/monitor-data`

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
  --job_id
    required    string    path    **参数解释**：
    
    迁移任务ID，用于唯一标识一个数据复制任务，在查询、修改、删除等操作中作为任务的识别凭证。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    UUID格式字符串。
    
    **默认取值**：
    
    不涉及
```

## 请求示例

```bash
hcloud DRS ShowMonitorData/v5 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  bandwidth
    string    **参数解释**：
    
    EIP带宽，用于评估公网传输速率是否满足迁移需求。单位：MB/s。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  is_src_normal
    boolean    **参数解释**：
    
    源库连接状态是否正常。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：源库连接正常
    - false：源库连接异常
    
    **默认取值**：
    
    不涉及
  is_dst_normal
    boolean    **参数解释**：
    
    目标库连接状态是否正常。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：目标库连接正常
    - false：目标库连接异常
    
    **默认取值**：
    
    不涉及
  src_offset
    string    **参数解释**：
    
    源库offset位点，用于判断源库数据同步进度。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  node_offset
    string    **参数解释**：
    
    迁移实例offset位点，用于判断迁移实例数据同步进度。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  dst_offset
    string    **参数解释**：
    
    目标库offset位点，用于判断目标库数据同步进度。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  src_delay
    integer    **参数解释**：
    
    源库时延，用于判断数据同步的实时性。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  dst_delay
    integer    **参数解释**：
    
    目标库时延，用于判断数据同步的实时性。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  src_rps
    string    **参数解释**：
    
    源库RPS（Requests Per Second，每秒请求数），用于评估源库的数据变更速率。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  src_io
    string    **参数解释**：
    
    源库IO（Input/Output，每秒输入输出操作量），用于评估源库的磁盘读写负载。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  dst_rps
    string    **参数解释**：
    
    目标库RPS（Requests Per Second，每秒请求数），用于评估目标库的数据写入速率。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  dst_io
    string    **参数解释**：
    
    目标库IO（Input/Output，每秒输入输出操作量），用于评估目标库的磁盘读写负载。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  trans_data
    string    **参数解释**：
    
    已迁移的数据量，用于评估迁移进度。单位：MB。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  trans_lines
    string    **参数解释**：
    
    已迁移的数据行数，用于评估迁移进度。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  used_volumes
    string    **参数解释**：
    
    迁移实例磁盘使用量，用于监控迁移实例存储容量。单位：GB。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  used_memory
    string    **参数解释**：
    
    迁移实例内存使用量，用于监控迁移实例内存消耗。单位：MB。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  used_cpu_percent
    string    **参数解释**：
    
    迁移实例CPU使用百分比，用于监控迁移实例计算负载。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  node_volume_size
    integer    **参数解释**：
    
    迁移实例磁盘总大小，与used_volumes配合评估磁盘使用率。单位：GB。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  node_memory_size
    integer    **参数解释**：
    
    迁移实例内存总大小，与used_memory配合评估内存使用率。单位：MB。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  update_time
    string    **参数解释**：
    
    监控数据的更新时间，UTC格式，如2023-07-19T03:09:25Z。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  apply_rate
    integer    **参数解释**：
    
    同步速度，用于评估数据回放速率。单位：byte/s。
    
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
  "apply_rate": 0,
  "bandwidth": "37",
  "dst_delay": 0,
  "dst_io": "0.0",
  "dst_offset": "mysql-bin.000646:196",
  "dst_rps": "0",
  "is_dst_normal": true,
  "is_src_normal": true,
  "node_memory_size": 8192,
  "node_offset": "mysql-bin.000646:196",
  "node_volume_size": 500,
  "sr_delay": 0,
  "sr_offset": "mysql-bin.000646:196",
  "src_io": "0.0",
  "src_rps": "0",
  "trans_data": "0",
  "trans_lines": "29",
  "update_time": "2023-07-19T03:09:25Z",
  "used_cpu_percent": "1.4",
  "used_memory": "2124",
  "used_volumes": "4"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
