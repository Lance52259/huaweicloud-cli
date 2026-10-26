# DeleteEquipmentStaticRouteConfig

删除智能企业网关设备静态路由配置

- 云服务：EC（EC）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{domain_id}}/enterprise-connect/intelligent-enterprise-gateway/{{ieg_id}}/equipment/{{equipment_id}}/static-route`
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
    required    string    query    接口名字
  --next_hop
    required    string    query    下一跳地址
  --prefix
    required    string    query    目标网络
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud EC DeleteEquipmentStaticRouteConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EC DeleteEquipmentStaticRouteConfig --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "value",
    "equipment_id": "value",
    "ieg_id": "value"
  },
  "query": {
    "interface_name": "value",
    "next_hop": "value",
    "prefix": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EC DeleteEquipmentStaticRouteConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
