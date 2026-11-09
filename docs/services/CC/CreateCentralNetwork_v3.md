# CreateCentralNetwork

创建中心网络。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/gcn/central-networks`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    账号ID。
  --central_network.name
    required    string    body    实例名称。
  --central_network.auto_associate_route_enabled
    optional    boolean    body    使能自动创建关联路由
  --central_network.auto_propagate_route_enabled
    optional    boolean    body    使能自动创建传播路由
  --central_network.description
    optional    string    body    实例描述。不支持 <>。
  --central_network.enterprise_project_id
    optional    string    body    实例所属企业项目ID。
  --central_network.policy_document.default_plane
    optional    string    body    中心网络默认平面的名称。
  --central_network.policy_document.er_instances.[N]
    optional    array<string>    body    中心网络实例详情。
  --central_network.policy_document.planes.[N]
    optional    array<string>    body    中心网络平面文档。
  --central_network.tags.[N].key
    optional    string    body    标签键，最大长度128个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，中文。
  --central_network.tags.[N].value
    optional    string    body    标签值，最大长度255个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，点“.”，中文。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CC CreateCentralNetwork/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC CreateCentralNetwork/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "central_network": {
      "auto_associate_route_enabled": true,
      "auto_propagate_route_enabled": true,
      "description": "description",
      "enterprise_project_id": "0c478f9e-73a4-4c45-b9bc-b2c3bfc0d4c0",
      "name": "name",
      "policy_document": {
        "default_plane": "default-plane",
        "er_instances": [
          {}
        ],
        "planes": [
          {}
        ]
      },
      "tags": [
        {
          "key": "key",
          "value": "value"
        }
      ]
    }
  },
  "path": {
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CC CreateCentralNetwork/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  request_id
    string    请求ID。
  central_network.id
    string    实例ID。
  central_network.name
    string    实例名称。
  central_network.description
    string    实例描述。不支持 <>。
  central_network.created_at
    string    实例创建时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  central_network.updated_at
    string    实例更新时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  central_network.domain_id
    string    实例所属账号ID。
  central_network.state
    string    中心网络状态。
    - AVAILABLE (可用)
    - UPDATING (处理中)
    - FAILED (失败)
    - CREATING (创建中)
    - DELETING (删除中)
    - DELETED (已删除)
    - RESTORING (恢复中)
  central_network.enterprise_project_id
    string    实例所属企业项目ID。
  central_network.tags.[N].key
    string    标签键，最大长度128个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，中文。
  central_network.tags.[N].value
    string    标签值，最大长度255个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，点“.”，中文。
  central_network.default_plane_id
    string    中心网络默认平面的ID。
  central_network.auto_associate_route_enabled
    boolean    使能自动创建关联路由
  central_network.auto_propagate_route_enabled
    boolean    使能自动创建传播路由
  central_network.planes.[N]
    array<string>    中心网络平面详情信息。
  central_network.er_instances.[N]
    array<string>    中心网ER实例列表。
  central_network.connections.[N]
    array<string>    中心网ER连接列表。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "central_network": {
    "created_at": "2023-10-09T06:22:40.856Z",
    "domain_id": "XXX",
    "enterprise_project_id": "0",
    "id": "e096c86f-817c-418c-945c-6b1d8860a15d",
    "name": "name",
    "state": "CREATING",
    "updated_at": "2023-10-09T06:22:40.856Z"
  },
  "request_id": "e9837622a6d4f31e4417b5432f42fafe"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
