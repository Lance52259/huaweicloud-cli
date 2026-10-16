# ListTagValues

查询指定区域的标签键下的所有标签值。

- 云服务：TMS（TMS）
- 接口版本：v1
- 请求方式：`GET /v1.0/tag-values`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud TMS ListTagValues --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud TMS ListTagValues --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud TMS ListTagValues --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
