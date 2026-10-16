# ListProjectSubnets

FusionCLoud场景下查询资源空间的子网信息。

curl命令调用示例:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://{endpoint}/rest/vdc/v3.0/projects/123/subnets"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|180次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.0/projects/{{project_id}}/subnets`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cloud_infra_id
    optional    string    query    资源池ID。
  --limit
    optional    integer    query    限制每页显示的条目数量，取值在1-100之间。
  --start
    optional    integer    query    分页查询的起始位置，取值在0-2147483647之间，默认从0开始。
  --version
    optional    string    query    地址类型,值域为ipv4或者ipv6。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListProjectSubnets --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListProjectSubnets --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cloud_infra_id": "value",
    "limit": 1,
    "start": 1,
    "version": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListProjectSubnets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "subnets": [
    {
      "cloud_infra_id": "FUSION_CLOUD_cn-region-1",
      "create_at": 1561014801631,
      "id": "648d4c17-002c-406c-a5f6-750fcfa9f509",
      "ip": "0.0.0.0",
      "mask": "xxx.0.0.0",
      "name": "nenennene",
      "project_id": "f5eea513747542d6856e1483ff6ac880",
      "subnet_pool_id": "47115a05-edf0-4e41-a0c7-7501665c2537",
      "subnet_pool_name": "default",
      "version": "ipv4"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
