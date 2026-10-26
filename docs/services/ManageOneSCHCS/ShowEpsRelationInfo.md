# ShowEpsRelationInfo

查询EPS资源借用方和借出方关系。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X GET
"https://{endpoint}/rest/vdc/v3.2/federation-hcs/relations/info?type=eps&local_id=xxx"
```
|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致,不一致时长<1分钟|
|吞吐量|120次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.2/federation-hcs/relations/info`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --type
    required    string    query    类型。取值范围，eps。
  --account_id
    optional    string    query    关联账号ID。
  --limit
    optional    integer    query    限制每页显示的条目数量，取值范围为1到500，默认为20。
  --local_id
    optional    string    query    资源借用方ID。
  --start
    optional    integer    query    分页查询的起始位置，取值范围为0到2147483647，默认从0开始。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ShowEpsRelationInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ShowEpsRelationInfo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "account_id": "value",
    "limit": 1,
    "local_id": "value",
    "start": 1,
    "type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ShowEpsRelationInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "xxx",
  "name": "xxx",
  "remotes": [
    {
      "account_id": "xxx",
      "id": "xxx",
      "name": "xxx"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
