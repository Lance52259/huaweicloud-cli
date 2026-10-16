# ListVDCTrees

查询指定VDC结构，结果包含上级VDC树及下级VDC树。

curl命令调用示例:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://{endpoint}/rest/vdc/v3.0/vdcs/113f4394-2f54-472f-b03f-aacbd98f9cb4/trees"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|150次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.0/vdcs/{{vdc_id}}/trees`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --vdc_id
    required    string    path    VDC id，只能包含小写字母、数字、中划线，长度在1-36之间。
  --contain_manager
    optional    boolean    query    是否包含业务主管信息。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ListVDCTrees --cli-profile=profileName --vdc_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "downs": [
    {
      "create_at": 1687826502000,
      "create_user_id": "510c437e123a4c4e9e0195194d1309a0",
      "create_user_name": null,
      "description": "xxx",
      "domain_id": "ab883c26af094f489b8b1133ce67cab7",
      "domain_name": "xxx",
      "ecs_used": 0,
      "enabled": true,
      "evs_used": 0,
      "extra": "",
      "id": "10937e31-d3dd-44ea-8717-395daa0f1ee4",
      "ldap_id": null,
      "level": 1,
      "mfa_status": false,
      "name": "xxx",
      "project_count": 0,
      "tag": "vdc",
      "top_vdc_id": "10937e31-d3dd-44ea-8717-395daa0f1ee4",
      "upper_vdc_id": "0",
      "upper_vdc_name": null,
      "utc_create_at": null
    }
  ],
  "uppers": [
    {
      "create_at": 1687826502000,
      "create_user_id": "510c437e123a4c4e9e0195194d1309a0",
      "create_user_name": null,
      "description": "xxx",
      "domain_id": "ab883c26af094f489b8b1133ce67cab7",
      "domain_name": "xxx",
      "ecs_used": 0,
      "enabled": true,
      "evs_used": 0,
      "extra": "",
      "id": "10937e31-d3dd-44ea-8717-395daa0f1ee4",
      "ldap_id": null,
      "level": 1,
      "mfa_status": false,
      "name": "xxx",
      "project_count": 0,
      "tag": "vdc",
      "top_vdc_id": "10937e31-d3dd-44ea-8717-395daa0f1ee4",
      "upper_vdc_id": "0",
      "upper_vdc_name": null,
      "utc_create_at": null
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
