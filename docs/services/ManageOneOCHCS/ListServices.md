# ListServices

查询云服务列表


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/serviceaccess/v3.0/services`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --cloud_infra_id
    required    string    query    资源池 ID，长度范围1~64字符。
  --service_name
    optional    string    query    服务名称，长度范围0~64字符，如nova、cinder、neutron。
```

## 请求示例

```bash
hcloud ManageOneOCHCS ListServices --cli-profile=profileName --cloud_infra_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "services": [
    {
      "description": null,
      "id": "225207e0cf1e4a82ba4258e655a24568",
      "ip": "x.x.x.x",
      "locales": "{\"en_us\":\"Virtual Private Cloud\",\"zh_cn\":\"Virtual Private Cloud\"}",
      "name": "neutron",
      "port": "443",
      "status": "enabled",
      "type": "network"
    }
  ],
  "total": 7
}
```

## 常见错误码

该云服务暂无内置错误码数据。
