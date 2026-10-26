# ListAgencyVdcs

查询代维管理员关联的租户列表。

curl命令调用示例:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://{endpoint}/rest/vdc/v3.0/agencies/2ab7110a69b24b91861264b62ab36e23/vdcs?start=0&limit=10"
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
- 请求方式：`GET /rest/vdc/v3.0/agencies/{{user_id}}/vdcs`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --user_id
    required    string    path    用户id，长度：1到36个字符。
  --limit
    optional    integer    query    限制每页显示的条目数量，取值范围为1到100，默认为20。
  --sort_dir
    optional    string    query    排序方向，取值范围asc，desc。
  --sort_key
    optional    string    query    排序字段，支持按name字段排序。
  --start
    optional    integer    query    分页查询的起始位置，取值范围为0到2147483647，默认从0开始。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ListAgencyVdcs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListAgencyVdcs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "user_id": "value"
  },
  "query": {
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
hcloud ManageOneSCHCS ListAgencyVdcs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total": 1,
  "vdcs": [
    {
      "create_at": "2018-07-12 14:21:53",
      "description": "1",
      "domain_id": "971eddb2e671429eb2593ea81499a9b3",
      "enabled": "1",
      "id": "f9557ce9-4cbb-4bfd-9b4e-34dd5d5eaa7f",
      "level": "1",
      "modify_at": "2018-07-12 14:21:53",
      "name": "cgmvdc07122",
      "upper_vdc_id": 0
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
