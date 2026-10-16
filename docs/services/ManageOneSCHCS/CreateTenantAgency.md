# CreateTenantAgency

创建租户支持的云服务委托。
如需指定区域创建，建议使用POST /rest/vdc/v3.0/vdc-agencies替代。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X POST -d "{json}" "https://{endpoint}/rest/vdc/v3.0/tenant-agencies"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|60次/分钟|
|吞吐量|10次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/vdc/v3.0/tenant-agencies`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --agency.agency_type
    required    string    body    委托的类型。
  --agency.display_name
    required    string    body    委托名称。
  --agency.duration
    required    string    body    委托关系持续时间，取值范围：FOREVER，ONEDAY。
  --agency.roles.[N]
    required    array<string>    body    权限列表。
  --agency.trust_service_id
    required    string    body    委托所属服务ID。
  --agency.description
    optional    string    body    委托的描述。
  --agency.vdc_id
    optional    string    body    委托所属VDC ID。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS CreateTenantAgency --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS CreateTenantAgency --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agency": {
      "agency_type": "value",
      "description": "value",
      "display_name": "value",
      "duration": "value",
      "roles": [
        {}
      ],
      "trust_service_id": "value",
      "vdc_id": "value"
    }
  }
}
```

```bash
hcloud ManageOneSCHCS CreateTenantAgency --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "agency": {
    "agency_type": "saphana",
    "create_time": "2017-01-04 09:09:15",
    "description": " testsfdaas",
    "display_name": "saphana",
    "domain_id": "0ae9c6993a2e47bb8c4c7a9bb8278d61",
    "duration": null,
    "expire_time": null,
    "id": "afca8ddf2e92469a8fd26a635da5206f",
    "name": "exampleagency",
    "trust_domain_id": "b3f266d0c08544a0859740de8b84e850",
    "trust_domain_name": "op_svc_ecs",
    "vdc_id": "0f1e8fb3c52e46cc8cb3c5b38a58ffa8"
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。
