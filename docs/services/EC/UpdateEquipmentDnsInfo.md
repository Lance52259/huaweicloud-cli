# UpdateEquipmentDnsInfo

更新智能企业网关设备主备DNS配置

- 云服务：EC（EC）
- 接口版本：v1
- 请求方式：`PUT /v1/{{domain_id}}/enterprise-connect/intelligent-enterprise-gateway/{{ieg_id}}/equipment/{{equipment_id}}/lan-interface/dns`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户账号ID
  --equipment_id
    required    string    path    智能企业网关设备ID
  --ieg_id
    required    string    path    智能企业网关ID
  --master_dns
    optional    string    body    主DNS
  --slave_dns
    optional    string    body    备DNS
```

## 请求示例

1. 执行 `hcloud EC UpdateEquipmentDnsInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EC UpdateEquipmentDnsInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "master_dns": "value",
    "slave_dns": "value"
  },
  "path": {
    "domain_id": "value",
    "equipment_id": "value",
    "ieg_id": "value"
  }
}
```

```bash
hcloud EC UpdateEquipmentDnsInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  master_dns
    string    主DNS
  slave_dns
    string    备DNS
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "master_dns": "192.168.0.1",
  "slave_dns": "192.168.1.1"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
