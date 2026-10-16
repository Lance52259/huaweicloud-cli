# ShowUserInfo

查询用户详情。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X GET  "https://{endpoint}/rest/vdc/v3.2/users/{user_id}"
```
|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致,不一致时长<1分钟|
|吞吐量|600次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.2/users/{{user_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --user_id
    required    string    path    用户id。
  --is_public_cloud
    optional    boolean    query    是否包含公有云信息。
  --is_query_agencies
    optional    boolean    query    是否查询用户关联的委托，当用户关联了委托时生效。
  --is_query_certificate
    optional    boolean    query    是否查询用户证书信息。
  --is_query_projects
    optional    boolean    query    是否查询资源空间，当被查询用户是代维用户时生效。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ShowUserInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ShowUserInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "user_id": "value"
  },
  "query": {
    "is_public_cloud": true,
    "is_query_agencies": true,
    "is_query_certificate": true,
    "is_query_projects": true
  }
}
```

```bash
hcloud ManageOneSCHCS ShowUserInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "federation_regions": [
    {
      "region_id": "xxx",
      "region_name": "{\"en_us\":\"xxx\",\"zh_cn\":\"xxx\"}",
      "system": "HCSO",
      "url": "xxxxx"
    }
  ],
  "user": {
    "access_mode": "0",
    "auth_type": "0",
    "certificate_info": {
      "signature_cert_sn": "xxx",
      "ukey_sn": "xxx"
    },
    "create_at": 0,
    "description": null,
    "display_name": "",
    "domain_id": "xxx",
    "domain_name": "xxx",
    "enabled": true,
    "group_count": null,
    "id": "xxx",
    "ldap_id": null,
    "level": "1",
    "login_at": 0,
    "name": "xxx",
    "preseted": false,
    "projects": [
      {
        "description": null,
        "iam_project_name": "xxx",
        "id": "0e28d07b3576424797125d0aa6822d83",
        "name": "xxx",
        "region_id": "cn-region-xxx"
      }
    ],
    "tag": "all",
    "tags": [
      {
        "key": "key001",
        "value": "value001"
      }
    ],
    "top_vdc_id": "xxx",
    "trust_domain_list": [
      {
        "agency_id": "0e28d07b3576424797125d0aa6822d83",
        "agency_name": "agencyName",
        "domain_id": "bad01262b07648efa0a1975393f018f0",
        "domain_name": "domainName"
      }
    ],
    "user_type": null,
    "vdc_id": "xxx",
    "vdc_name": "xxx"
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。
