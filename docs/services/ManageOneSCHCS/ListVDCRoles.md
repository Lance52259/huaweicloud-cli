# ListVDCRoles

查询角色列表。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X GET "https://access{endpoint}/rest/vdc/v3.0/roles"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|240次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.0/roles`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --display_name
    optional    string    query    显示名称，1到128位。
  --limit
    optional    string    query    限制每页显示的条目数量，默认为1000。
  --sort_dir
    optional    string    query    排序方向，取值范围asc，desc，默认为asc。
  --sort_key
    optional    string    query    排序字段，默认为id。
  --start
    optional    string    query    分页查询的起始位置，取值范围为0到2147483647，默认从0开始。
  --tenant_id
    optional    string    query    VDC用户需传入租户或VDC的ID，代维管理员用户需传入代维租户或VDC的ID，运营管理员等其他用户可以不用此参数查询。
  --tenant_name
    optional    string    query    租户名称，长度为1-64位。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListVDCRoles --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListVDCRoles --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "display_name": "value",
    "limit": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": "value",
    "tenant_id": "value",
    "tenant_name": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListVDCRoles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "roles": [
    {
      "catalog": null,
      "description": "xxx",
      "display_name": "xxx",
      "flag": null,
      "id": "1c335bfbe8db42b7bc14ba684c8c07c8",
      "is_default": "false",
      "name": "xxx",
      "policy": null,
      "role_type": "1",
      "status": "available",
      "tenant_name": "xxx",
      "third_roles": [],
      "vdc_id": "3712227b-070c-4ca1-b5ba-20ef6011490a"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
