# GetAssignRoles

查询委托权限。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X GET "https://ip:port/rest/vdc/v3.0/vdc-agencies/06b38f8a54f7454d92c7768c627019ab/roles"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|210次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.0/vdc-agencies/{{agency_id}}/roles`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --agency_id
    required    string    path    委托ID。
```

## 请求示例

```bash
hcloud ManageOneSCHCS GetAssignRoles --cli-profile=profileName --agency_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "roles": [
    {
      "app_name": null,
      "catalog": "VDC",
      "cloud_platform": null,
      "description": "Permission to manage services in the VDC that the user group belongs to and its lower-level VDCs",
      "description_cn": "具有所属VDC及下级VDC的业务管理权限",
      "display_name": "VDC Admin",
      "domain_id": null,
      "domain_name": null,
      "flag": "",
      "id": "52c77e00ef5e430fbabb6a1b18b20ca3",
      "inherit": false,
      "name": "vdc_adm",
      "policy": null,
      "projects": [
        {
          "display_name": "xxx",
          "id": "ffc8ff410bed405db4574a237213247e",
          "name": "xxx"
        }
      ],
      "tag": null,
      "type": "XA",
      "vdcs": []
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
