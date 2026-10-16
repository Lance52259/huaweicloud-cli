# ListPublishedTemplates

查询模板列表，推荐使用/v1/templates/query接口。

- 云服务：DevStar（DevStar）
- 接口版本：v1
- 请求方式：`GET /v1/templates`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言类型，缺省值为“zh-cn”。
    
    枚举值：
    - zh-cn：中文
    - en-us：英文
  --keyword
    optional    string    query    搜索关键字，支持按名称和描述搜索，默认null。
  --limit
    optional    integer    query    每页的模板条数，默认10。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，offset大于等于0。
```

## 请求示例

1. 执行 `hcloud DevStar ListPublishedTemplates --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DevStar ListPublishedTemplates --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "keyword": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DevStar ListPublishedTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    返回模板的数量。
  templates.[N].id
    string    模板id。
  templates.[N].title
    string    模板名。
  templates.[N].description
    string    模板描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "templates": [
    {
      "description": "这是一个测试模板",
      "id": "406dd67aaa7b401892ede527b9966d33",
      "title": "测试模板"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DEVSTAR.1001",
  "error_msg": "limit : 非法参数"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
