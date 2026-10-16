# ShowSilvanRegionDetail

'根据region seq_id获取region详情'

curl调用示例:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -X GET "https://{endpoint}/silvan/rest/v1.0/regions/{seq_id}"
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /silvan/rest/v1.0/regions/{{seq_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --seq_id
    required    integer    path    region的标识Id
```

## 请求示例

```bash
hcloud ManageOneSCHCS ShowSilvanRegionDetail --cli-profile=profileName --seq_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "active": true,
  "created": "2016-02-03 21:26:27",
  "domainType": "MX",
  "id": "cn-suzhou-1",
  "lastModified": "2016-02-03 21:26:27",
  "locale": "en-us",
  "name": "CN Suzhou 1",
  "seqId": 10,
  "type": "public"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
