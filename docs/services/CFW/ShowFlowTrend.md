# ShowFlowTrend

查询会话趋势

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cfw/logs/flow-trend`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fw_instance_id
    required    string    query    **参数解释**：
    防火墙ID，用户创建防火墙实例后产生的唯一ID，配置后可区分不同防火墙，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --log_type
    required    string    query    **参数解释**：
    日志类型
    **约束限制**：
    不涉及
    **取值范围**：
    internet为南北向日志、nat为nat场景日志，vpc为东西向日志，vgw为vgw场景日志
    **默认取值**：
    不涉及
  --asset_type
    optional    string    query    **参数解释**：
    IP类型
    **约束限制**：
    不涉及
    **取值范围**：
    public 公网IP
    private 私网IP
    open_port
    **默认取值**：
    不涉及
  --direction
    optional    string    query    **参数解释**：
    会话方向
    **约束限制**：
    不涉及
    **取值范围**：
    in2out为出云方向 out2in为入云方向
    **默认取值**：
    不涉及
  --end_time
    optional    integer    query    **参数解释**：
    结束时间
    **约束限制**：
    不涉及
    **取值范围**：
    毫秒级时间戳
    **默认取值**：
    不涉及
  --ip
    optional    array<string>    query    ips
  --range
    optional    integer    query    **参数解释**：
    时间范围 
    **约束限制**：
    不涉及
    **取值范围**：
    0为近一时 1近一天 2近七天  
    **默认取值**：
    不涉及
  --start_time
    optional    integer    query    **参数解释**：
    开始时间
    **约束限制**：
    不涉及
    **取值范围**：
    毫秒级时间戳
    **默认取值**：
    不涉及
  --vgw_id
    optional    array<string>    query    **参数解释**：
    VGW ID
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --vpc
    optional    array<string>    query    vpcs
```

## 请求示例

1. 执行 `hcloud CFW ShowFlowTrend --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ShowFlowTrend --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "asset_type": "value",
    "direction": "value",
    "end_time": 1,
    "fw_instance_id": "value",
    "ip": [
      "value1"
    ],
    "log_type": "value",
    "range": 1,
    "start_time": 1,
    "vgw_id": [
      "value1"
    ],
    "vpc": [
      "value1"
    ]
  }
}
```

```bash
hcloud CFW ShowFlowTrend --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.records.[N].agg_time
    integer    **参数解释**：
    聚合时间点
    **取值范围**：
    不涉及
  data.records.[N].in_bps
    number    **参数解释**：
    入方向bps
    **取值范围**：
    不涉及
  data.records.[N].out_bps
    number    **参数解释**：
    出方向bps
    **取值范围**：
    不涉及
  data.total
    integer    **参数解释**：
    总数
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "records": [
      {
        "agg_time": 1751522040000,
        "in_bps": 0,
        "out_bps": 0
      }
    ],
    "total": 60
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CFW.00200007",
  "error_msg": "时间范围错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
