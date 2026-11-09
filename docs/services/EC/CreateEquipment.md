# CreateEquipment

激活智能企业网关设备

- 云服务：EC（EC）
- 接口版本：v1
- 请求方式：`POST /v1/{{domain_id}}/enterprise-connect/intelligent-enterprise-gateway/{{ieg_id}}/equipment`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud EC CreateEquipment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EC CreateEquipment --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "esn": "21500104832SMB507357",
    "ha_type": "Active",
    "name": "equipment-0afe",
    "type": "standard"
  },
  "path": {
    "domain_id": "value",
    "ieg_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EC CreateEquipment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    智能企业网关设备ID
  ieg_id
    string    智能企业网关ID
  esn
    string    esn
  name
    string    设备名字
  type
    string    设备类型
  ha_type
    string    高可用类型
  version
    string    设备软件版本
  active_at
    string    激活时间
  go_live_at
    string    上线时间
  start_up_at
    string    设备启动时间
  cloud_access_status
    string    VPN状态
  status
    string    状态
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
