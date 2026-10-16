# ShowFlowDetail

查询流量日志统计详情，如统计某个源IP访问详情

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cfw/logs/flow-detail`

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
  --item
    required    string    query    **参数解释**：
    聚合类型
    **约束限制**：
    不涉及
    **取值范围**：
    src_ip 源IP
    dst_ip 目的IP
    dst_port 目的端口
    protocol　协议
    dst_host　目的域名
    app　应用
    dst_region_name　目的地区
    src_region_name　源地区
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
  --value
    required    string    query    **参数解释**：
    统计对象
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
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
```

## 请求示例

1. 执行 `hcloud CFW ShowFlowDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ShowFlowDetail --skeleton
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
    "item": "value",
    "log_type": "value",
    "range": 1,
    "start_time": 1,
    "value": "value",
    "vgw_id": [
      "value1"
    ]
  }
}
```

```bash
hcloud CFW ShowFlowDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.app_count
    integer    **参数解释**：
    应用统计
    **取值范围**：
    不涉及
  data.bytes
    number    **参数解释**：
    字节数
    **取值范围**：
    不涉及
  data.dst_ip_count
    integer    **参数解释**：
    目的IP计数
    **取值范围**：
    不涉及
  data.dst_port_count
    integer    **参数**：
    目的端口计数
    **取值范围**：
    不涉及
  data.end_time
    integer    **参数解释**：
    结束时间
    **取值范围**：
    不涉及
  data.records.[N].app
    string    **参数解释**：
    应用
    **取值范围**：
    不涉及
  data.records.[N].bytes
    number    **参数解释**：
    字节数
    **取值范围**：
    不涉及
  data.records.[N].dst_associate_instance_type
    string    **参数解释**：
    目的IP关联资产类型
    **取值范围**：
    不涉及
  data.records.[N].dst_device_name
    string    **参数解释**：
    目的IP关联资产名称
    **取值范围**：
    不涉及
  data.records.[N].dst_ip
    string    **参数解释**：
    目的IP
    **取值范围**：
    不涉及
  data.records.[N].dst_port
    string    **参数解释**：
    目的端口
    **取值范围**：
    不涉及
  data.records.[N].dst_host
    string    **参数解释**：
    目的域名
    **取值范围**：
    不涉及
  data.records.[N].dst_region_id
    string    **参数解释**：
    目的regionID
    **取值范围**：
    不涉及
  data.records.[N].dst_region_name
    string    **参数解释**：
    目的地区
    **取值范围**：
    不涉及
  data.records.[N].end_time
    integer    **参数解释**：
    结束时间
    **取值范围**：
    不涉及
  data.records.[N].protocol
    string    **参数解释**：
    协议
    **取值范围**：
    不涉及
  data.records.[N].request_byte
    number    **参数解释**：
    请求字节数
    **取值范围**：
    不涉及
  data.records.[N].response_byte
    number    **参数解释**：
    响应字节数
    **取值范围**：
    不涉及
  data.records.[N].sessions
    integer    **参数解释**：
    会话数量
    **取值范围**：
    不涉及
  data.records.[N].src_associate_instance_type
    string    **参数解释**：
    源IP关联资产类型
    **取值范围**：
    不涉及
  data.records.[N].src_device_name
    string    **参数解释**：
    源IP关联资产名称
    **取值范围**：
    不涉及
  data.records.[N].src_ip
    string    **参数解释**：
    源IP
    **取值范围**：
    不涉及
  data.records.[N].src_region_id
    string    **参数解释**：
    源地区 ID
    **取值范围**：
    不涉及
  data.records.[N].src_region_name
    string    **参数解释**：
    源地区
    **取值范围**：
    不涉及
  data.records.[N].start_time
    integer    **参数解释**：
    会话开始时间
    **取值范围**：
    不涉及
  data.request_byte
    number    **参数解释**：
    请求字节数
    **取值范围**：
    不涉及
  data.response_byte
    number    **参数解释**：
    响应字节数
    **取值范围**：
    不涉及
  data.sessions
    integer    **参数解释**：
    会话次数
    **取值范围**：
    不涉及
  data.src_ip_count
    integer    **参数解释**：
    源IP计数
    **取值范围**：
    不涉及
  data.start_time
    integer    **参数解释**：
    开始时间
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "app_count": 1,
    "bytes": 10219,
    "dst_port_count": 1,
    "end_time": 1751355533000,
    "records": [
      {
        "app": "HTTP",
        "bytes": 10219,
        "dst_ip": "100.93.12.160",
        "dst_port": "8080",
        "end_time": 1751355533000,
        "protocol": "TCP",
        "request_byte": 5357,
        "response_byte": 4862,
        "sessions": 11,
        "src_associate_instance_type": "PORT",
        "src_device_name": "ecs_172",
        "src_ip": "100.93.2.30",
        "start_time": 1751355362000
      }
    ],
    "request_byte": 5357,
    "response_byte": 4862,
    "sessions": 11,
    "src_ip_count": 1,
    "start_time": 1751355362000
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
