# ListLabels

查询标签

- 云服务：OSM（OSM）
- 接口版本：v2
- 请求方式：`GET /v2/servicerequest/labels`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言环境，值为通用的语言描述字符串，比如zh-cn等，默认为zh-cn。
    
    会根据语言环境对应展示一些国际化的信息，比如工单类型名称等。
  --X-Site
    optional    integer    header    对接站点信息。
    
    0（中国站） 1（国际站），不填的话默认为0。
  --X-Time-Zone
    optional    string    header    环境时区，值为通用的时区描述字符串，比如GMT+8等，默认为GMT+8。
    
    涉及时间的数据会根据环境时区处理。
  --label_id
    optional    integer    query    标签标识
  --limit
    optional    integer    query    查询数量，默认10，最大100
  --name
    optional    string    query    标签名称，最大64，支持模糊查询
  --offset
    optional    integer    query    查询偏移量，默认0
```

## 请求示例

1. 执行 `hcloud OSM ListLabels --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OSM ListLabels --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "label_id": 1,
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

```bash
hcloud OSM ListLabels --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总数
  label_list.[N].label_id
    integer    标签标识
  label_list.[N].name
    string    标签名称
  label_list.[N].color
    string    标签颜色
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "label_list": [
    {
      "color": "#000000",
      "label_id": 1,
      "label_name": "test"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
