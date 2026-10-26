# CountInstances

查询资源实例数量信息。

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/tenant-resource/v1/instances/count/{{dimension-name}}/{{dimension-id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --dimension-id
    required    string    path    维度ID。
  --dimension-name
    required    string    path    维度名称。
  --inherit
    optional    string    query    继承关系，是否包含子树，默认false。
```

## 请求示例

```bash
hcloud ManageOneOCHCS CountInstances --cli-profile=profileName --dimension-id=value --dimension-name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "objList": [
    {
      "count": 0,
      "serviceName": "ECS"
    },
    {
      "count": 0,
      "serviceName": "EVS"
    },
    {
      "count": 0,
      "serviceName": "VPC"
    },
    {
      "count": 0,
      "serviceName": "BMS"
    },
    {
      "count": 0,
      "serviceName": "ELB"
    },
    {
      "count": 0,
      "serviceName": "VFW"
    },
    {
      "count": 0,
      "serviceName": "EIP"
    },
    {
      "count": 0,
      "serviceName": "IMS"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
