# ListDDosStatus

查询用户所有EIP的Anti-DDoS防护状态信息，用户的EIP无论是否绑定到云服务器，都可以进行查询。

- 云服务：AntiDDoS（AntiDDoS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/antiddos`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ips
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

1. 执行 `hcloud AntiDDoS ListDDosStatus/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AntiDDoS ListDDosStatus/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "ips": "value",
    "limit": "value",
    "offset": "value",
    "status": "value"
  }
}
```

```bash
hcloud AntiDDoS ListDDosStatus/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
  ddosStatus.[N].product_type
    string    EIP所属类型，可选范围：
    - Anti-DDoS：eip属于Anti-DDoS流量清洗
    - CNAD：eip属于DDoS原生高级防护
  ddosStatus.[N].status
    string    防护状态，可选范围：
    - normal：表示正常
    - configging：表示设置中
    - notConfig：表示未设置
    - packetcleaning：表示清洗
    - packetdropping：表示黑洞
  ddosStatus.[N].clean_threshold
    integer    清洗阈值
  ddosStatus.[N].block_threshold
    string    黑洞阈值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ddosStatus": [
    {
      "block_threshold": "\u003e=20Gbps",
      "clean_threshold": 1000,
      "floating_ip_address": "10.10.10.10",
      "floating_ip_id": "xxxxxxxx-xxxx-4947-9fa8-dda843ae5d1d",
      "product_type": "CNAD",
      "status": "normal"
    },
    {
      "block_threshold": "\u003e=20Gbps",
      "clean_threshold": 120,
      "floating_ip_address": "11.11.11.11",
      "floating_ip_id": "xxxxxxxx-xxxx-4d33-a2dc-2ace2d0283de",
      "product_type": "Anti-DDoS",
      "status": "normal"
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
