# ListVdcExternalNetworks

查询租户外部网络列表。

curl命令调用示例:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://{endpoint}/rest/vdc/v3.0/vdcs/external-networks"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|120次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.0/vdcs/{{vdc_id}}/external-networks`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --vdc_id
    required    string    path    租户ID，只能包含小写字母、数字、中划线，长度在1-36之间。
  --cloud_infra_id
    required    string    query    资源池ID，长度在1-64之间。
  --limit
    optional    integer    query    限制每页显示的条目数量，取值在0-100之间。
  --name
    optional    string    query    精确搜索网络名称，支持中文、英文、数字、中划线、下划线，长度在1-64位之间。
  --start
    optional    integer    query    分页查询的起始位置，取值在0-2147483647之间，默认从0开始。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListVdcExternalNetworks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListVdcExternalNetworks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "vdc_id": "value"
  },
  "query": {
    "cloud_infra_id": "value",
    "limit": 1,
    "name": "value",
    "start": 1
  }
}
```

```bash
hcloud ManageOneSCHCS ListVdcExternalNetworks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "external_networks": [
    {
      "description": "",
      "group": "group1",
      "id": "a4b8666e-540b-4030-8ca0-fab05f478f86",
      "location": null,
      "name": "dummy_external_network",
      "service_availability_zones": [
        "fsp137.type1"
      ],
      "service_types": [
        "Location"
      ]
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
