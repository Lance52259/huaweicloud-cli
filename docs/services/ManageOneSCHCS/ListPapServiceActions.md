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

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ListPapServiceActions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListPapServiceActions --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ListPapServiceActions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
