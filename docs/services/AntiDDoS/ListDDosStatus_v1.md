# ListDDosStatus

查询用户所有EIP的Anti-DDoS防护状态信息，用户的EIP无论是否绑定到云服务器，都可以进行查询。

- 云服务：AntiDDoS（AntiDDoS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/antiddos`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ip
    optional    string    query    IP地址，支持IPv4格式和IPv6格式输入，支持部分查询。例如“？ip=192.168”，会返回192.168.111.1和10.192.168.8所对应的EIP防护状态。
  --limit
    optional    string    query    返回结果个数限制，取值范围：1~100
  --offset
    optional    string    query    偏移量，取值范围：0~2147483647
  --status
    optional    string    query    可选范围：
    - normal：表示正常
    - configging：表示设置中
    - notConfig：表示未设置
    - packetcleaning：表示清洗
    - packetdropping：表示黑洞
    
    不带此参数默认所有列表，以neutron查询到的顺序为准。
```

## 请求示例

1. 执行 `hcloud AntiDDoS ListDDosStatus/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AntiDDoS ListDDosStatus/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "ip": "value",
    "limit": "value",
    "offset": "value",
    "status": "value"
  }
}
```

```bash
hcloud AntiDDoS ListDDosStatus/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    弹性IP总数
  ddosStatus.[N].floating_ip_id
    string    EIP的ID
  ddosStatus.[N].floating_ip_address
    string    浮动IP地址
  ddosStatus.[N].network_type
    string    EIP所属类型，可选范围：
    - EIP：未绑定到ECS的EIP或绑定到ECS的EIP
    - ELB：绑定到ELB的EIP
  ddosStatus.[N].status
    string    防护状态，可选范围：
    - normal：表示正常
    - configging：表示设置中
    - notConfig：表示未设置
    - packetcleaning：表示清洗
    - packetdropping：表示黑洞
  ddosStatus.[N].blackhole_endtime
    integer    黑洞结束时间
  ddosStatus.[N].protect_type
    string    防护类型
  ddosStatus.[N].traffic_threshold
    integer    流量阈值
  ddosStatus.[N].http_threshold
    integer    http流量阈值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ddosStatus": [
    {
      "blackhole_endtime": 0,
      "floating_ip_address": "139.9.116.167",
      "floating_ip_id": "18e6ace5-eb36-4196-a15e-1e000c24e026",
      "http_threshold": 0,
      "network_type": "EIP",
      "protect_type": "default",
      "status": "normal",
      "traffic_threshold": 99
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
