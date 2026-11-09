# ShowEquipmentStaticRouteInfo

查询智能企业网关设备静态路由配置

- 云服务：EC（EC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/enterprise-connect/intelligent-enterprise-gateway/{{ieg_id}}/equipment/{{equipment_id}}/static-route`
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
```

## 请求示例

```bash
hcloud EC ShowEquipmentStaticRouteInfo --cli-profile=profileName --domain_id=value --equipment_id=value --ieg_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  static_routes.[N].prefix
    string    目标网络
  static_routes.[N].next_hop
    string    下一跳地址
  static_routes.[N].interface_name
    string    接口名字
  static_routes.[N].priority
    integer    优先级
  static_routes.[N].track_nqa
    boolean    自动检测
  static_routes.[N].post_to_cloud
    boolean    发布到企业连接网络
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "static_routes": [
    {
      "interface_name": "GigabitEthernet0/0/1",
      "next_hop": "100.64.1.1",
      "post_to_cloud": false,
      "prefix": "100.64.0.0/10",
      "priority": 60,
      "track_nqa": true
    }
  ]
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
