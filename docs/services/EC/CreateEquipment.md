# CreateEquipment

激活智能企业网关设备

- 云服务：EC（EC）
- 接口版本：v1
- 请求方式：`POST /v1/{{domain_id}}/enterprise-connect/intelligent-enterprise-gateway/{{ieg_id}}/equipment`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户账号ID
  --ieg_id
    required    string    path    智能企业网关ID
  --esn
    required    string    body    esn
  --ha_type
    required    string    body    高可用类型
  --name
    required    string    body    设备名称
  --type
    required    string    body    设备类型
```

## 请求示例

1. 执行 `hcloud EC CreateEquipment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EC CreateEquipment --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "esn": "value",
    "ha_type": "value",
    "name": "value",
    "type": "value"
  },
  "path": {
    "domain_id": "value",
    "ieg_id": "value"
  }
}
```

```bash
hcloud EC CreateEquipment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  active_at
    string    激活时间
  cloud_access_status
    string    VPN状态
  esn
    string    esn
  go_live_at
    string    上线时间
  ha_type
    string    高可用类型
  id
    string    智能企业网关设备ID
  ieg_id
    string    智能企业网关ID
  name
    string    设备名字
  start_up_at
    string    设备启动时间
  status
    string    状态
  type
    string    设备类型
  version
    string    设备软件版本
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "active_at": "2021-12-22T09:12:33.001Z",
  "cloud_access_status": "NORMAL",
  "esn": "ieg001esn1",
  "go_live_at": "2021-12-22T09:12:33.001Z",
  "ha_type": "Active",
  "id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
  "ieg_id": "d1da07b-861d-447d-8233-1aff4d767825",
  "name": "ieg001_1",
  "start_up_at": "2021-12-22T09:12:33.001Z",
  "status": "ONLINE",
  "type": "standard",
  "version": "V300R019C13SPC200"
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
