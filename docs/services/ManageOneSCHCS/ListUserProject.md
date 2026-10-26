# ListUserProject

查询用户关联的资源空间列表。如果资源空间关联了多个地域，region_id/region_name/region_status 字段不会返回相关信息，请使用 /rest/vdc/v3.1/users/{user_id}/projects 替代。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X GET "https://{endpoint}/rest/vdc/v3.0/users/02a360946d0c432ead6af207d4221813/projects?start=0&limit=10&rel_projects=true" 
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|300次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.0/users/{{user_id}}/projects`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --user_id
    required    string    path    用户id。长度：1到36个字符 。
  --limit
    optional    string    query    分页查询每页数量。最小值：1，最大值：100 ，默认值：10。
  --name
    optional    string    query    名称字段支持模糊搜索，长度：1到64个字符。
  --project_id
    optional    string    query    查询用户关联的指定的资源空间，长度：1到36个字符。
  --rel_projects
    optional    boolean    query    用户与资源空间的关系。
  --sort_dir
    optional    string    query    排序方向。枚举值：desc和asc。默认值：asc。
  --sort_key
    optional    string    query    排序字段。枚举值：name。默认值：name。
  --start
    optional    string    query    分页查询起始索引。最小值：0，最大值：2147483647 ，默认值：0。
  --tenant_id
    optional    string    query    VDC ID，长度为1到36位。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ListUserProject --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListUserProject --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "user_id": "value"
  },
  "query": {
    "limit": "value",
    "name": "value",
    "project_id": "value",
    "rel_projects": true,
    "sort_dir": "value",
    "sort_key": "value",
    "start": "value",
    "tenant_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ListUserProject --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "projects": [
    {
      "description": "",
      "domain_id": "40f25e72939646838a1b62846d564b9b",
      "enabled": false,
      "id": "badbeb7e028f4de398ae5a1c157a8f4e",
      "level": 1,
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
      "level": 1,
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
