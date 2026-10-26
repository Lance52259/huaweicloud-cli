# ListResourceRecords

对租户资源的全生命周期进行跟踪，提供租户资源变更记录查询。
curl调用示例:
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:XXXX" -H 'Content-Type:application/json;charset=utf8' -X GET https://accessip:port/rest/resource-lifecycle/v3.0/records/resource/{resource_id}?project_id={project_id}&limit={limit}&start={start}
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/resource-lifecycle/v3.0/records/resource/{{resource_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --x-language
    optional    string    header    语言类型：中文zh-cn、英文en-us。
  --resource_id
    required    string    path    资源ID，最大长度64。
  --limit
    required    string    query    分页查询每页查询数据条数的最大值，取值范围：1~50， 默认值：10。
  --project_id
    required    string    query    Resource Set ID，最大长度36。
  --start
    required    string    query    分页查询的起始值，取值范围：0~1000000，默认值：0。
  --cloud_infra_id
    optional    string    query    云资源池ID，最大长度64。
  --region_id
    optional    string    query    区域id。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ListResourceRecords --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListResourceRecords --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "resource_id": "value"
  },
  "query": {
    "cloud_infra_id": "value",
    "limit": "value",
    "project_id": "value",
    "region_id": "value",
    "start": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ListResourceRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "records": [
    {
      "cloud_infra_id": "2k9dj28oo2182adk12ldld234r44h877",
      "operate_time": "2017-07-27 10:11:52",
      "operate_type": "apply",
      "operator_id": "vdcuser008",
      "operator_name": "vdcuser008",
      "order_id": "2k9dj28oo2182adk12ldld234r44h89f",
      "resource_id": "64f74bf0-486c-4bfb-9f4a-71992addfcf1",
      "resource_name": "resourceName",
      "resource_orgin": "moorderservice",
      "resource_owner": "vdcuser008",
      "resource_specification": {
        "CPU": "4",
        "memory": "8"
      }
    },
    {
      "cloud_infra_id": "2k9dj28oo2182adk12ldld234r44h877",
      "operate_time": "2017-07-27 11:11:52",
      "operate_type": "apply",
      "operator_id": "vdcuser009",
      "operator_name": "vdcuser009",
      "order_id": "2k9dj28oo2182adk12ldld234r44h89g",
      "resource_id": "64f74bf0-486c-4bfb-9f4a-71992addfcf2",
      "resource_name": "resourceName2",
      "resource_orgin": "moorderservice",
      "resource_owner": "vdcuser009",
      "resource_specification": {
        "CPU": "4",
        "memory": "8"
      }
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务暂无内置错误码数据。
