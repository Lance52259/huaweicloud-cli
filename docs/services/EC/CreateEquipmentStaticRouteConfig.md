# CreateEquipmentStaticRouteConfig

创建智能企业网关设备静态路由配置

- 云服务：EC（EC）
- 接口版本：v1
- 请求方式：`POST /v1/{{domain_id}}/enterprise-connect/intelligent-enterprise-gateway/{{ieg_id}}/equipment/{{equipment_id}}/static-route`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    租户账号ID
  --equipment_id
    required    string    path    智能企业网关设备ID
  --ieg_id
    required    string    path    智能企业网关ID
  --interface_name
    required    string    body    接口名字
  --next_hop
    required    string    body    下一跳地址
  --post_to_cloud
    required    boolean    body    发布到企业连接网络
  --prefix
    required    string    body    目标网络
  --track_nqa
    required    boolean    body    自动检测
  --priority
    optional    integer    body    优先级
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud EC CreateEquipmentStaticRouteConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EC CreateEquipmentStaticRouteConfig --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "interface_name": "string",
    "next_hop": "string",
    "post_to_cloud": true,
    "prefix": "string",
    "priority": 0,
    "track_nqa": true
  },
  "path": {
    "domain_id": "value",
    "equipment_id": "value",
    "ieg_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EC CreateEquipmentStaticRouteConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  prefix
    string    目标网络
  next_hop
    string    下一跳地址
  interface_name
    string    接口名字
  priority
    integer    优先级
  track_nqa
    boolean    自动检测
  post_to_cloud
    boolean    发布到企业连接网络
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "interface_name": "GigabitEthernet0/0/1",
  "next_hop": "192.168.1.0",
  "post_to_cloud": true,
  "prefix": "192.168.1.1/24",
  "priority": 10,
  "track_nqa": true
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
