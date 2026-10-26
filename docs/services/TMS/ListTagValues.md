# ListTagValues

查询指定区域的标签键下的所有标签值。

- 云服务：TMS（TMS）
- 接口版本：v1
- 请求方式：`GET /v1.0/tag-values`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --key
    required    string    query    标签键
  --limit
    optional    integer    query    查询记录数。
    最小为1，最大为200，未输入时默认为200。
  --marker
    optional    string    query    分页位置标识（索引）。
    从marker指定索引的下一条数据开始查询。
    说明：
    查询第一页数据时，不需要传入此参数，查询后续页码数据时，将查询前一页数据响应体中marker值配入此参数，当返回的next_marker为空时表示查询到最后一页。
  --region_id
    optional    string    query    区域ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud TMS ListTagValues --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud TMS ListTagValues --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "key": "value",
    "limit": 1,
    "marker": "value",
    "region_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud TMS ListTagValues --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  values.[N]
    array<string>    查询到的标签值列表
  page_info.next_marker
    string    分页位置标识（索引）
  page_info.current_count
    integer    当前页标签值的数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": [
    {
      "current_count": 10,
      "next_marker": "xxxxx"
    }
  ],
  "values": [
    "ENV1",
    "ENV2"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
