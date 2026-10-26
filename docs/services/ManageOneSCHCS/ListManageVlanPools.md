# ListManageVlanPools

查询指定DVS下的管理VLAN信息。


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/orchestration/v3.0/fcvpc/manage-vlanpools`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    语言信息。
  --cloud_infra_id
    required    string    query    云资源池ID。
  --dvs_urn
    required    string    query    DVS标识。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ListManageVlanPools --cli-profile=profileName --cloud_infra_id=value --dvs_urn=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "manage_vlanpools": [
    {
      "end": 102,
      "start": 101
    },
    {
      "end": 303,
      "start": 301
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
