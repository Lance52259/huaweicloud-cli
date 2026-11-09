# CreateEnhancedConnection

该API用于创建与其他服务的增强型跨源连接。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v2.0/{{project_id}}/datasource/enhanced-connections`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --dest_network_id
    required    string    body    对应服务的子网网络ID，即为需要建立连接的服务所在的子网。
  --dest_vpc_id
    required    string    body    对应服务的vpc的ID。
  --name
    required    string    body    连接名称。长度64，数字字母下划线组成。
  --elastic_resource_pools.[N]
    optional    array<string>    body    弹性资源池列表。
  --hosts.[N].ip
    optional    string    body    主机对应的IPv4地址。
  --hosts.[N].name
    optional    string    body    自定义主机名称。长度128，数字字母下划线("_")横杠("-")句点(".")组成，字母开头。
  --queues.[N]
    optional    array<string>    body    需要使用跨源的队列列表。
  --routetable_id
    optional    string    body    对应服务的子网关联的路由表。
  --tags.[N].key
    optional    string    body    参数解释:  键 示例: key
    约束限制:  长度大于等于1且小于等于128
    取值范围: 无
    默认取值: 无
  --tags.[N].value
    optional    string    body    参数解释:  值 示例: value
    约束限制:  长度大于等于1且小于等于255
    取值范围: 无
    默认取值: 无
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DLI CreateEnhancedConnection --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI CreateEnhancedConnection --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "dest_network_id": "78f2562a-36e4-4b39-95b9-f5aab22e1281",
    "dest_vpc_id": "22094d8f-c310-4621-913d-4c4d655d8495",
    "elastic_resource_pools": [
      {}
    ],
    "hosts": [
      {
        "ip": "192.168.0.2",
        "name": "ecs-97f8-0001"
      }
    ],
    "name": "test",
    "queues": [
      {}
    ],
    "routetable_id": "string",
    "tags": [
      {
        "key": "key",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI CreateEnhancedConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  connection_id
    string    连接ID，用于标识跨源连接的UUID。
  is_success
    boolean    执行请求是否成功。“true”表示请求执行成功。
  message
    string    系统提示信息，执行成功时，信息可能为空。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "connection_id": "2a620c33-5609-40c9-affd-2b6453071b0f",
  "is_success": true,
  "message": "message"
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
