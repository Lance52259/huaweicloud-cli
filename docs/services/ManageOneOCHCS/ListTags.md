# ListTags

查询运维侧标签。


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/cmdbtag/v1/tags`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --pageNo
    required    integer    query    分页。
  --pageSize
    required    integer    query    分页大小。
  --tagTypeId
    required    string    query    标签类型id。
  --name
    optional    string    query    标签的value。
  --source
    optional    string    query    标签来源。
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS ListTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ListTags --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "name": "value",
    "pageNo": 1,
    "pageSize": 1,
    "source": "value",
    "tagTypeId": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS ListTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "datas": [
    {
      "columns": {
        "value1": "owner",
        "value2": "123",
        "value3": "example@example.com"
      },
      "id": "123",
      "key": "key1",
      "resourceDetail": "Switch:1;Rack Server:2;Storage:1;Virtual Private Cloud:2;Elastic Cloud Server:5;",
      "value": "value"
    }
  ],
  "errorMsg": null,
  "pageNo": 1,
  "pageSize": 20,
  "retCode": "00000000",
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
