# ListPapServiceActions

查询策略详情。

curl命令调用示例:
```
curl -i -k -H 'Accept:application/json' -H 'Content-Type:application/json;charset=utf8' -H "x-auth-token:$token" -X GET https:/{endpoint}/rest/vdc/v3.0/PAP/services/4c232b325ea64e869c89a0de184b19b9/actions
```
|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致,不一致时长<1分钟|
|吞吐量|60次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.0/PAP/services/{{service_id}}/actions`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --service_id
    required    string    path    云服务ID。
  --action_type
    optional    string    query    action类型表示。
  --domain_id
    optional    string    query    domain标识，长度为1到36位。租户侧用户必须携带此参数。
  --resource
    optional    string    query    状态。
  --status
    optional    string    query    状态。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListPapServiceActions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListPapServiceActions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "service_id": "value"
  },
  "query": {
    "action_type": "value",
    "domain_id": "value",
    "resource": "value",
    "status": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListPapServiceActions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "actions": [
    {
      "actionInfo": {
        "actionGroup": "Permissions",
        "actionType": "action",
        "app_name": "SC",
        "description": {
          "en-us": "View the resource list",
          "zh-cn": "查看资源列表"
        },
        "link": {
          "en-us": "http://xxx",
          "zh-cn": "http://yyy"
        },
        "name": "moscapp:resource-cloud-resources:list",
        "order_no": 2101,
        "parent_id": "moscapp:resource-cloud-resources:console",
        "remark": {
          "en-us": "View all data under Resource List.",
          "zh-cn": "拥有资源列表下所有数据的查看权限"
        },
        "scope": "all",
        "sm_role_group": [
          "sys_adm"
        ],
        "status": "Enabled",
        "vdc_level": 0,
        "version": "1.0"
      },
      "catalog": "2",
      "id": "64ab71394c214806850554b21a5b779d",
      "product": "ManageOne",
      "serviceId": "ccdd7ac5b7634873b2ac522b8e2bc6e7"
    }
  ],
  "projectActions": null
}
```

## 常见错误码

该云服务暂无内置错误码数据。
