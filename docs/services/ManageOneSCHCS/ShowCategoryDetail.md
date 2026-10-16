# ShowCategoryDetail

查询产品目录信息详情

curl调用示例:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -d "{"id": 0,"name": "Home","order": 0,"css": "Home","locale": "en-us"}" -X GET "https://{endpoint}/silvan/rest/v1.0/categories/2"
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /silvan/rest/v1.0/categories/{{seq_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --seq_id
    required    integer    path    产品目录序列Id
```

## 请求示例

```bash
hcloud ManageOneSCHCS ShowCategoryDetail --cli-profile=profileName --seq_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "css": "Home",
  "id": 0,
  "locale": "zh-cn",
  "name": "Home",
  "order": 0,
  "seqId": 1454754124512
}
```

## 常见错误码

该云服务暂无内置错误码数据。
