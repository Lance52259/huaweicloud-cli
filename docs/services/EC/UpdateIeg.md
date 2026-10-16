# UpdateIeg

根据智能企业网关ID，更新智能企业网关

- 云服务：EC（EC）
- 接口版本：v1
- 请求方式：`PUT /v1/{{domain_id}}/enterprise-connect/intelligent-enterprise-gateway/{{ieg_id}}`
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
  --high_availability
    optional    string    body    高可用性
  --name
    optional    string    body    智能企业网关名字
```

## 请求示例

1. 执行 `hcloud EC UpdateIeg --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EC UpdateIeg --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "high_availability": "value",
    "name": "value"
  },
  "path": {
    "domain_id": "value",
    "ieg_id": "value"
  }
}
```

```bash
hcloud EC UpdateIeg --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  area_id
    string    大区ID
  bind_ecn
    string    绑定的企业连接网络ID
  created_at
    string    创建时间
  domain_id
    string    租户账号ID
  enterprise_project_id
    string    企业项目ID
  equipment_infos
    array    ieg设备信息
  equipment_infos.active_at
    string    激活时间
  equipment_infos.cloud_access_status
    string    VPN状态
  equipment_infos.esn
    string    esn
  equipment_infos.go_live_at
    string    上线时间
  equipment_infos.ha_type
    string    高可用类型
  equipment_infos.id
    string    智能企业网关设备ID
  equipment_infos.ieg_id
    string    智能企业网关ID
  equipment_infos.name
    string    设备名字
  equipment_infos.start_up_at
    string    设备启动时间
  equipment_infos.status
    string    状态
  equipment_infos.type
    string    设备类型
  equipment_infos.version
    string    设备软件版本
  equipment_type
    string    设备类型
  frozen_effect
    integer    冻结效果
  high_availability
    string    高可用性
  id
    string    智能企业网关ID
  name
    string    智能企业网关名字
  order_id
    string    包周期场景下购买的订单号，按需场景下为空
  product_id
    string    包周期场景下购买的订单号，按需场景下为空
  project_id
    string    项目ID
  status
    string    状态
  updated_at
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "area_id": "china",
  "bind_ecn": "d290f1ee-6c54-4b01-90e6-d701748f0851",
  "created_at": "2023-05-05T06:29:06.73Z",
  "domain_id": "f86340b28ce632fe9a2fw55ff7e1fa4f",
  "enterprise_project_id": "0",
  "equipment_infos": [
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
  ],
  "equipment_type": "standard",
  "frozen_effect": 0,
  "high_availability": "single",
  "id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
  "name": "ieg-001",
  "order_id": "CS2307171547SZKKG",
  "product_id": "OFFI862240918276292608",
  "project_id": "0605768a0a80d5762f80c006c7e484aa",
  "status": "ONLINE",
  "updated_at": "2023-05-05T06:29:06.73Z"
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
