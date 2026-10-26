# GetSecurityGroup

根据指定ID查询指定安全组详情。


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/orchestration/v3.0/fcvpc/security-groups/{{security_group_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    语言信息。
  --security_group_id
    required    string    path    安全组ID。
  --cloud_infra_id
    required    string    query    云资源池ID。
```

## 请求示例

```bash
hcloud ManageOneSCHCS GetSecurityGroup --cli-profile=profileName --security_group_id=value --cloud_infra_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "security_group": {
    "id": "123",
    "rules": "2",
    "sgDesc": "123",
    "sgId": "321",
    "sgName": "321",
    "vmList": [
      {
        "status": "",
        "vmId": "123",
        "vmName": "123"
      }
    ],
    "vmNum": "1"
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。
