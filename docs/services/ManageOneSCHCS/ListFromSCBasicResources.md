# ListFromSCBasicResources

查询资源列表。

curl调用示例:
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:XXXX" -H 'Content-Type:application/json;charset=utf8' -X GET https://accessip:port/rest/resource-lifecycle/v3.0/records/basic-resource?resource_type=ecs
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/resource-lifecycle/v3.0/records/basic-resource`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --x-language
    optional    string    header    语言信息。
  --resource_type
    required    string    query    资源类型。
  --application_id
    optional    string    query    应用id。
  --cloud_infra_id
    optional    string    query    云资源池ID，1~64位。
  --enterprise_project_id
    optional    string    query    配额单元id。
  --limit
    optional    integer    query    分页条数，最大值为100。
  --region_id
    optional    string    query    区域ID。
  --resource_id
    optional    string    query    资源ID。
  --resource_name
    optional    string    query    资源名称。
  --resource_status
    optional    string    query    资源的状态。
  --start
    optional    integer    query    起始分页。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ListFromSCBasicResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListFromSCBasicResources --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "application_id": "value",
    "cloud_infra_id": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "region_id": "value",
    "resource_id": "value",
    "resource_name": "value",
    "resource_status": "value",
    "resource_type": "value",
    "start": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ListFromSCBasicResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "application_name_list": [
        "xx",
        "xxx"
      ],
      "enterprise_project_id": "",
      "enterprise_project_name": "",
      "region_id": "",
      "resource_id": "",
      "resource_name": "",
      "resource_type": "",
      "vdc_name": ""
    }
  ],
  "total": 10
}
```

## 常见错误码

该云服务暂无内置错误码数据。
