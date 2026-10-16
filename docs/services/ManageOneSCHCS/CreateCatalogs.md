# CreateCatalogs

新增服务分类信息

curl调用示例:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -d "{"seqId": 2,"id": 0,"name": "Home","order": 0,"css": "Home","locale": "en-us"}" -X POST "https://{endpoint}/silvan/rest/v1.0/catalogs"
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /silvan/rest/v1.0/catalogs`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    指定新增服务分类信息语言中文zh-cn英文en-us
  --css
    required    string    body    服务分类css，由不带<、>、'、 "的字符组成，长度范围1~100
  --id
    required    integer    body    服务分类Id
  --locale
    required    string    body    服务分类语言，中文为“zh-cn”，英文为“en-us”
  --name
    required    string    body    服务分类名称，由不带<、>、'、 "的字符组成，长度范围1~100
  --order
    required    integer    body    服务分类顺序
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS CreateCatalogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS CreateCatalogs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "css": "value",
    "id": 1,
    "locale": "value",
    "name": "value",
    "order": 1
  }
}
```

```bash
hcloud ManageOneSCHCS CreateCatalogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "operate": "success",
  "seqId": 101
}
```

## 常见错误码

该云服务暂无内置错误码数据。
