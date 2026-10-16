# ListFlowLogs

查询流日志

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cfw/logs/flow`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_time
    required    integer    query    结束时间，以毫秒为单位的时间戳，如1718936272648
  --fw_instance_id
    required    string    query    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
  --limit
    required    integer    query    每页显示个数，范围为1-1024
  --start_time
    required    integer    query    开始时间，以毫秒为单位的时间戳，如1718936272648
  --app
    optional    string    query    规则应用类型包括：“HTTP”，“HTTPS“，“TLS1“，“DNS”，“SSH”，“MYSQL”，“SMTP”，“RDP”，“RDPS”，“VNC”，“POP3”，“IMAP4”，“SMTPS”，“POP3S”，“FTPS”，“ANY”,“BGP”等。
  --direction
    optional    string    query    方向，包含in2out，out2in
  --dst_city_name
    optional    string    query    目的城市名称
  --dst_host
    optional    string    query    目的主机
  --dst_ip
    optional    string    query    目的IP
  --dst_port
    optional    integer    query    目的端口
  --dst_province_name
    optional    string    query    目的省份名称
  --dst_region_name
    optional    string    query    目的region名称
  --enterprise_project_id
    optional    string    query    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取，用户未开启企业项目时为0
  --log_id
    optional    string    query    文档ID,第一页为空，其他页不为空，其他页可取上一次查询最后一条数据的log_id
  --log_type
    optional    string    query    **参数解释**：
    日志类型
    **约束限制**：
    不涉及
    **取值范围**：
    internet为南北向日志、nat为nat场景日志，vpc为东西向日志，vgw为vgw场景日志
    **默认取值**：
    不涉及
  --next_date
    optional    integer    query    下个日期，当是第一页时为空，不是第一页时不为空，其他页可取上一次查询最后一条数据的start_time
  --offset
    optional    integer    query    偏移量：指定返回记录的开始位置，必须为数字，取值范围为大于0，首页时为空，非首页时不为空
  --protocol
    optional    string    query    协议类型，包含TCP, UDP，ICMP，ICMPV6等。
  --src_city_name
    optional    string    query    源城市名称
  --src_ip
    optional    string    query    源IP
  --src_port
    optional    integer    query    源端口
  --src_province_name
    optional    string    query    源省份名称
  --src_region_name
    optional    string    query    源region名称
```

## 请求示例

1. 执行 `hcloud CFW ListFlowLogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ListFlowLogs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app": "value",
    "direction": "value",
    "dst_city_name": "value",
    "dst_host": "value",
    "dst_ip": "value",
    "dst_port": 1,
    "dst_province_name": "value",
    "dst_region_name": "value",
    "end_time": 1,
    "enterprise_project_id": "value",
    "fw_instance_id": "value",
    "limit": 1,
    "log_id": "value",
    "log_type": "value",
    "next_date": 1,
    "offset": 1,
    "protocol": "value",
    "src_city_name": "value",
    "src_ip": "value",
    "src_port": 1,
    "src_province_name": "value",
    "src_region_name": "value",
    "start_time": 1
  }
}
```

```bash
hcloud CFW ListFlowLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.total
    integer    查询流日志返回值记录总数
  data.limit
    integer    每页显示个数，范围为1-1024
  data.records.[N].bytes
    number    字节
  data.records.[N].direction
    string    方向，有内到外（in2out）和外到内（out2in）两种
  data.records.[N].packets
    integer    字节包数
  data.records.[N].start_time
    integer    开始时间，以毫秒为单位的时间戳，如1718936272648
  data.records.[N].end_time
    integer    结束时间，以毫秒为单位的时间戳，如1718936272648
  data.records.[N].log_id
    string    文档ID
  data.records.[N].src_ip
    string    源IP
  data.records.[N].src_port
    integer    源端口
  data.records.[N].dst_ip
    string    目的IP
  data.records.[N].app
    string    规则应用类型包括：“HTTP”，“HTTPS”，“TLS1”，“DNS”，“SSH”，“MYSQL”，“SMTP”，“RDP”，“RDPS”，“VNC”，“POP3”，“IMAP4”，“SMTPS”，“POP3S”，“FTPS”，“ANY”,“BGP”等。
  data.records.[N].dst_port
    integer    目的端口
  data.records.[N].protocol
    string    协议类型:TCP为6,UDP为17,ICMP为1,ICMPV6为58,ANY为-1,手动类型不为空，自动类型为空
  data.records.[N].dst_host
    string    目标主机
  data.records.[N].dst_region_id
    string    目的地域id
  data.records.[N].dst_region_name
    string    目的地域名称
  data.records.[N].src_region_id
    string    源地域id
  data.records.[N].src_region_name
    string    源地域名称
  data.records.[N].dst_province_id
    string    目的省份id
  data.records.[N].dst_province_name
    string    目的省份名称
  data.records.[N].dst_city_id
    string    目的城市id
  data.records.[N].dst_city_name
    string    目的城市名称
  data.records.[N].src_province_id
    string    源省份id
  data.records.[N].src_province_name
    string    源省份名称
  data.records.[N].src_city_id
    string    源城市id
  data.records.[N].src_city_name
    string    源城市名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "limit": 10,
    "records": [
      {
        "app": "SSH",
        "bytes": 34.5,
        "direction": "out2in",
        "dst_city_id": "dst city id",
        "dst_city_name": "dst city name",
        "dst_ip": "100.95.148.49",
        "dst_port": 22,
        "dst_province_id": "dst province id",
        "dst_province_name": "dst province name",
        "end_time": 1664155493000,
        "log_id": "76354",
        "packets": 25,
        "protocol": "TCP",
        "src_city_id": "source city id",
        "src_city_name": "source city name",
        "src_ip": "100.93.27.17",
        "src_port": 49634,
        "src_province_id": "source province id",
        "src_province_name": "source province name",
        "start_time": 1664155428000
      }
    ],
    "total": 1
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CFW.00500002",
  "error_msg": "时间间距错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
