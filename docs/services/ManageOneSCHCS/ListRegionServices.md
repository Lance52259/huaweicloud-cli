# ListRegionServices

查询支持的云服务列表。
curl调用示例：
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:xxxxx" -H 'Content-Type:application/json;charset=utf8' -X GET  https://accessip:port/rest/order/v3.0/orders/sa-fb-1/services
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/order/v3.0/orders/{{region_id}}/services`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言类型：中文zh-cn、英文en-us。
  --region_id
    required    string    path    Region ID,最大长度36。。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ListRegionServices --cli-profile=profileName --region_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "services": [
    {
      "service_id": "evs",
      "service_name": "Elastic Volume Service"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
