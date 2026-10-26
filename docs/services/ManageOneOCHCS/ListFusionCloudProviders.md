# ListFusionCloudProviders

查询HUAWEI CLOUD Stack CPS物理资源池网络列表。仅6.3.1版本支持，后续版本废弃。

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/serviceaccess/v3.0/fusioncloud-providers`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --region_id
    required    string    query    HUAWEI CLOUD Stack地域ID。
```

## 请求示例

```bash
hcloud ManageOneOCHCS ListFusionCloudProviders --cli-profile=profileName --region_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "provider": [
    {
      "description": "default physical network.",
      "name": "physnet1",
      "om_vlan": null,
      "vlanpool": {
        "end": "4000",
        "start": "1"
      }
    },
    {
      "description": null,
      "name": "123",
      "om_vlan": "",
      "vlanpool": {
        "end": "4000",
        "start": "1"
      }
    },
    {
      "description": null,
      "name": "vf001",
      "om_vlan": "",
      "vlanpool": {
        "end": "4000",
        "start": "1"
      }
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
