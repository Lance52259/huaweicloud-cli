# ReportResourceTags

上报标签关联资源。
```
 curl -i -k -H "Content-Type: application/json" -H "Accept:application/json"  -H "x-auth-token:" -X POST "https://{endpoint}/rest/tag/v3.0/tags/resources"  -d '{"resourceTags": [{ "key": "XXX","value": "XXX","region_id": "XXX","project_id": "XXX","resource_id": "XXX","resource_name": "XXXX","resource_type": "XXX","operation_type": "add|delete|delete_resource","operate_time": "20220709021737"}]}'

```
|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致,不一致时长<1分钟|
|吞吐量|60次/分钟|
|吞吐量|10次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/tag/v3.0/tags/resources`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --resourceTags.[N].operate_time
    required    string    body    操作时间，最大长度32个字节，格式：YYYYMMDDHH24MISS。
  --resourceTags.[N].operation_type
    required    string    body    操作类型：add：关联；delete：删除资源与标签关系，以标签为维度；delete_resource：删除资源与标签关系，以资源为维度。
  --resourceTags.[N].region_id
    required    string    body    实例所在Region的ID，最大长度36个字节。
  --resourceTags.[N].resource_id
    required    string    body    资源ID，最大长度36个字节。
  --resourceTags.[N].resource_name
    required    string    body    资源名称，无名称传-(中划线),最大长度256个字节。
  --resourceTags.[N].resource_type
    required    string    body    资源类型，即云服务ServiceID，最大长度32个字节。
  --resourceTags.[N].cloud_infra_id
    optional    string    body    实例所在资源池的ID，最大长度36个字节。
  --resourceTags.[N].key
    optional    string    body    标签的键，key最大长度36字符，由英文字母、数字、下划线、中划线、中文字符组成，不能以双下划线开头。
  --resourceTags.[N].project_id
    optional    string    body    实例所属Project的ID，最大长度36个字节。
  --resourceTags.[N].value
    optional    string    body    标签value，最大长度43字符，由英文字母、数字、下划线、点、中划线、中文字符组成。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ReportResourceTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ReportResourceTags --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "resourceTags": [
      {
        "cloud_infra_id": "value",
        "key": "value",
        "operate_time": "value",
        "operation_type": "value",
        "project_id": "value",
        "region_id": "value",
        "resource_id": "value",
        "resource_name": "value",
        "resource_type": "value",
        "value": "value"
      }
    ]
  }
}
```

```bash
hcloud ManageOneSCHCS ReportResourceTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
