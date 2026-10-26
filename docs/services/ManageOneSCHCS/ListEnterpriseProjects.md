# ListEnterpriseProjects

查询配额单元列表，支持分页和排序。

curl命令调用示例:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://ip:port/rest/vdc/v3.2/enterprise-projects?start=0&limit=10"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|270次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.2/enterprise-projects`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --limit
    optional    integer    query    限制每页显示的条目数量，取值在1-1000之间。
  --name
    optional    string    query    配额单元名称。
  --start
    optional    integer    query    分页查询的起始位置，取值在0-2147483647之间，默认从0开始。
  --vdc_id
    optional    string    query    所属VDC ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ListEnterpriseProjects --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListEnterpriseProjects --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "limit": 1,
    "name": "value",
    "start": 1,
    "vdc_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ListEnterpriseProjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enterprise_projects": [
    {
      "create_at": 1619164655233,
      "description": null,
      "domain_id": "48f67fbd359742d4a2a79a3eb23ff448",
      "domain_name": "domain-1",
      "end_time": 0,
      "id": "9e0197aa-2375-4981-80fd-9f71e9d5d829",
      "name": "ep-1",
      "owner_id": null,
      "owner_name": null,
      "start_time": 0,
      "status": "NORMAL",
      "type": "DEFAULT",
      "vdc_id": "f8d82832-eee1-4ea8-afb7-5cba2d28e99e",
      "vdc_name": "czz-1"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
