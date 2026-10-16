# ListGroupVdcs

查询用户组授权的 VDC 列表。

curl命令调用示例:

```

curl -v -H "Content-Type:application/json" -X GET
"https://ip:port/rest/vdc/v3.2/groups/02a360946d0c432ead6af207d4221813/vdcs?limit=10"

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
- 请求方式：`GET /rest/vdc/v3.2/groups/{{group_id}}/vdcs`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --group_id
    required    string    path    用户组id
  --limit
    optional    integer    query    分页查询每页数量。最小值：1，最大值：1000 ，默认值：100。
  --name
    optional    string    query    VDC 名称
  --sort_dir
    optional    string    query    排序方向。枚举值：desc和asc。默认值：asc。
  --sort_key
    optional    string    query    排序字段。枚举值：level、name、create_at。默认值：level。
  --start
    optional    integer    query    分页查询起始索引。最小值：0，最大值：2147483647 ，默认值：0。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListGroupVdcs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListGroupVdcs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "group_id": "value"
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

```bash
hcloud ManageOneSCHCS ListGroupVdcs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total": 15,
  "vdcs": [
    {
      "create_at": 1704704087000,
      "description": null,
      "domain_id": "3017a9fca36a4077b62125d0378da6a6",
      "domain_name": "domain_th",
      "id": "c5fc2d57-fc6f-47ae-96cc-fed856314e98",
      "level": 1,
      "modify_at": 1704704087000,
      "name": "domain_th",
      "upper_vdc_id": "0"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
