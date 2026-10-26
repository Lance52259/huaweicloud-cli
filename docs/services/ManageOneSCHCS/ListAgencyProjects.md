# ListAgencyProjects

代维管理员查询指定租户中的资源空间列表。
接口已废弃，建议使用GET /rest/vdc/v3.1/agencies/projects替代。

curl命令调用示例:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://{endpoint}/rest/vdc/v3.0/agencies/projects?start=0&limit=10&domain_id=xxx"
```
|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|240次/分钟|
|吞吐量|30次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.0/agencies/projects`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    query    domain标识，长度为1到36位。
  --limit
    optional    integer    query    限制每页显示的条目数量，取值范围为1到1000，默认为20。参数校验时为1到2147483647。
  --sort_dir
    optional    string    query    排序方向，取值范围asc，desc。
  --sort_key
    optional    string    query    排序字段，支持按name字段排序。
  --start
    optional    integer    query    分页查询的起始位置，取值范围为0到2147483647，默认从0开始。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ListAgencyProjects --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListAgencyProjects --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "domain_id": "value",
    "limit": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "start": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ListAgencyProjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "projects": [
    {
      "description": "first",
      "display_name": "xxx",
      "domain_id": "06f9793e5cea464a8d67b71cbc1241c4",
      "enabled": true,
      "id": "010faa49f7de4286a225e9e941d72510",
      "name": "gwproject1510829583",
      "region_id": "cn-global-1",
      "region_name": {
        "en_us": "cn-global-1",
        "zh_cn": "cn-global-1"
      },
      "region_status": "normal",
      "tenant_id": "8b12291f-f503-4340-b587-75ef82170153",
      "tenant_name": "gwtenant1110580136"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
