# ShowHealthNodeInfo

查询支持健康检查的节点信息接口

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /oc/fusioncare/check-nodes`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
```

## 请求示例

```bash
hcloud ManageOneOCHCS ShowHealthNodeInfo --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "nodeInfo": [
    {
      "id": 1046,
      "nodeIp": "192.168.121.171",
      "nodeName": "MOC-OM-Global-Service02",
      "nodeType": "MO",
      "version": "6.3.RC1"
    },
    {
      "id": 1049,
      "nodeIp": "192.168.121.176",
      "nodeName": "MOC-Global-IAMService01",
      "nodeType": "IAM",
      "version": "6.3.RC1"
    },
    {
      "id": 1050,
      "nodeIp": "192.168.121.168",
      "nodeName": "Beta2-mo-Deploy01",
      "nodeType": "MO",
      "version": "6.3.RC1"
    }
  ],
  "version": "8.0.3"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
