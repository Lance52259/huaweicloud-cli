# ValidateTagPermissions

资源绑定、解绑定标签鉴权接口，用于校验资源绑定或解绑定标签前的权限。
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
- 请求方式：`POST /rest/tag/v3.0/tags/authen`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --user_id
    required    string    body    运营面用户ID，最大长度36个字节。
  --bind_tags.[N].key
    optional    string    body    标签的键，最大长度36个字符。
  --bind_tags.[N].value
    optional    string    body    标签的值，最大长度43字符。
  --cloud_infra_id
    optional    string    body    实例所在资源池的ID，最大长度36个字节。
  --project_id
    optional    string    body    实例所属Project的ID，最大长度36个字节。
  --region_id
    optional    string    body    实例所在Region的ID，最大长度36个字节。
  --resource_id
    optional    string    body    绑定的资源ID，最大长度36个字节。
  --unbind_tags.[N].key
    optional    string    body    标签的键，最大长度36个字符。
  --unbind_tags.[N].value
    optional    string    body    标签的值，最大长度43字符。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ValidateTagPermissions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ValidateTagPermissions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bind_tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "cloud_infra_id": "value",
    "project_id": "value",
    "region_id": "value",
    "resource_id": "value",
    "unbind_tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "user_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ValidateTagPermissions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
