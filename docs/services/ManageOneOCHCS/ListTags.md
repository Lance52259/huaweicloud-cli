# ListTags

查询运维侧标签。


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/cmdbtag/v1/tags`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS ListTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ListTags --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS ListTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
