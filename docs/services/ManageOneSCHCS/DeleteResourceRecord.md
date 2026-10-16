# DeleteResourceRecord

删除资源及对应的记录。

curl调用示例:
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:XXXX" -H 'Content-Type:application/json;charset=utf8' -X DELETE -d'{json}'  https://accessip:port/rest/resource-lifecycle/v3.0/records/resource/{resource_id}
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`DELETE /rest/resource-lifecycle/v3.0/records/resource/{{resource_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言类型：中文zh-cn、英文en-us。
  --resource_id
    required    string    path    资源ID，最大长度64。
  --cloud_infra_id
    optional    string    body    云资源池ID，1~64位。
  --region_id
    optional    string    body    区域ID。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS DeleteResourceRecord --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS DeleteResourceRecord --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cloud_infra_id": "value",
    "region_id": "value"
  },
  "path": {
    "resource_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS DeleteResourceRecord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
