# UpdateUserTags

修改用户标签。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X POST -d "{json}" "https://{endpoint}/rest/vdc/v3.0/users/{user_id}/tags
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
- 请求方式：`POST /rest/vdc/v3.0/users/{{user_id}}/tags`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --user_id
    required    string    path    用户 ID，长度：1到36个字符。
  --add_tags.[N].key
    optional    string    body    标签key。
  --add_tags.[N].value
    optional    string    body    标签value。
  --delete_tags.[N].key
    optional    string    body    标签key。
  --delete_tags.[N].value
    optional    string    body    标签value。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS UpdateUserTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS UpdateUserTags --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "add_tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "delete_tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "user_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS UpdateUserTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
