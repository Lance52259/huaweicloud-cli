# ShowProjectDetails

查询资源空间详情。如果资源空间关联了多个地域，region_id/region_name/region_status 字段不会返回相关信息，请使用 /rest/vdc/v3.1/projects/{project_id} 替代。

curl命令调用示例:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://{endpoint}/rest/vdc/v3.0/projects/113f4394-2f54-472f-b03f-aacbd98f9cb4"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|300次/分钟|
|吞吐量|60次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.0/projects/{{project_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service_id
    optional    string    query    service 标识，长度1-255之间。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ShowProjectDetails --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "project": {
    "azs": [
      {
        "az_id": "4616189618054758402",
        "az_name": "80FCAZ",
        "az_status": "normal",
        "cloud_infra_id": "VRM_fm-test",
        "cloud_infra_name": "VRM_fm-test",
        "cloud_infra_status": "normal"
      },
      {
        "az_id": "4616189618054758401",
        "az_name": "90FCAZ",
        "az_status": "normal",
        "cloud_infra_id": "VRM_fm-test",
        "cloud_infra_name": "VRM_fm-test",
        "cloud_infra_status": "normal"
      }
    ],
    "description": "",
    "domain_id": "40f25e72939646838a1b62846d564b9b",
    "enabled": true,
    "id": "45c290a4407b4aa8b07a3dbcc6548288",
    "name": "project2",
    "region_id": "fm-test",
    "region_name": {
      "en_us": "fm-test",
      "zh_cn": "fm-162_166_7_193"
    },
    "region_status": "normal",
    "support_services": [],
    "tenant_id": "d97e5e2b-be4e-4328-ae9a-28e06c2c1b0f",
    "tenant_name": "gwvdc0903",
    "type": "vdc"
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。
