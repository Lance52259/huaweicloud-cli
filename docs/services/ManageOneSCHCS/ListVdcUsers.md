# ListVdcUsers

查询VDC用户列表。
8.5.0版本后，该接口默认会返回北向账号（user_type=4）。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X GET  "https://{endpoint}/rest/vdc/v3.2/vdcs/{vdc_id}/users"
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
- 请求方式：`GET /rest/vdc/v3.2/vdcs/{{vdc_id}}/users`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --vdc_id
    required    string    path    VDC id，只能包含小写字母、数字、中划线，长度在1-36之间。
  --limit
    optional    integer    query    限制每页显示的条目数量，最小值：1，最大值：100 ，默认值：10。
  --name
    optional    string    query    按照名称或显示名字段模糊搜索。长度：1到128个字符。
  --sort_dir
    optional    string    query    排序方向。枚举值：desc 和asc，默认值：asc。
  --sort_key
    optional    string    query    排序字段。枚举值：name。默认值为name。
  --start
    optional    integer    query    分页查询的起始位置，最小值：0 ，最大值：2147483647 ，默认值：0。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ListVdcUsers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListVdcUsers --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "vdc_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ListVdcUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total": 1,
  "users": [
    {
      "access_mode": "0",
      "auth_type": "0",
      "create_at": "xxx",
      "description": null,
      "display_name": "",
      "domain_id": "xxx",
      "domain_name": "xxx",
      "enabled": true,
      "group_count": null,
      "id": "xxx",
      "ldap_id": null,
      "login_at": 0,
      "name": "xxx",
      "preseted": false,
      "tag": "all",
      "user_type": null,
      "vdc_id": "xxx",
      "vdc_name": "xxx"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
