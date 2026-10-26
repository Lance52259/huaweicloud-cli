# ListVDCProjects

查询指定VDC中的资源空间列表。如果资源空间关联了多个地域，region_id/region_name/region_status 字段不会返回相关信息，请使用 /rest/vdc/v3.1/vdcs/{vdc_id}/projects 替代。

curl命令调用示例:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://{endpoint}/rest/vdc/v3.0/vdcs/113f4394-2f54-472f-b03f-aacbd98f9cb4/projects"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|600次/分钟|
|吞吐量|80次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.0/vdcs/{{vdc_id}}/projects`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --vdc_id
    required    string    path    VDC id，只能包含小写字母、数字、中划线，长度在1-36之间。
  --limit
    optional    string    query    分页查询每页数量，取值范围1-1000。
  --name
    optional    string    query    模糊搜索所使用的名称字段，长度在1-64之间，仅支持数字大小写字母下划线。
  --region_id
    optional    string    query    地域标识，长度在1-32位，包含数字字母中划线。
  --sort_dir
    optional    string    query    排序方向，取值范围asc，desc。
  --sort_key
    optional    string    query    排序字段，只支持名称排序。
  --start
    optional    string    query    分页查询起始索引，取值范围0-2147483647。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ListVDCProjects --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListVDCProjects --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "vdc_id": "value"
  },
  "query": {
    "limit": "value",
    "name": "value",
    "region_id": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ListVDCProjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "projects": [
    {
      "domain_id": "40f25e72939646838a1b62846d564b9b",
      "enabled": false,
      "id": "badbeb7e028f4de398ae5a1c157a8f4e",
      "name": "gwvdc0903",
      "region_id": "",
      "region_name": null,
      "region_status": "",
      "tenant_id": "d97e5e2b-be4e-4328-ae9a-28e06c2c1b0f",
      "tenant_name": "gwvdc0903"
    },
    {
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
      "tenant_id": "d97e5e2b-be4e-4328-ae9a-28e06c2c1b0f",
      "tenant_name": "gwvdc0903"
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务暂无内置错误码数据。
