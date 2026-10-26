# ListModulesDetail

查询插件列表

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`GET /v2/extensions/modules`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --locations.[N]
    required    array<string>    query    扩展点
  --limit
    optional    integer    query    每页显示数
  --name
    optional    string    query    名称
  --offset
    optional    integer    query    页码
  --productLine
    optional    string    query    产品线
  --project_uuid
    optional    string    query    项目uuid
  --region_name
    optional    string    query    区域名
  --tags.[N]
    optional    array<string>    query    标签
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsPipeline ListModulesDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline ListModulesDetail --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "limit": 1,
    "locations.[N]": [
      "value1"
    ],
    "name": "value",
    "offset": 1,
    "productLine": "value",
    "project_uuid": "value",
    "region_name": "value",
    "tags.[N]": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsPipeline ListModulesDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": null,
  "result": {
    "test": {
      "data": [],
      "total": 0
    }
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
