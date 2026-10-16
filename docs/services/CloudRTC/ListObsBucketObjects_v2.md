# ListObsBucketObjects

查询OBS桶下对象列表

- 云服务：CloudRTC（CloudRTC）
- 接口版本：v2
- 请求方式：`GET /v2/rtc-ops/buckets/objects`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --bucket
    required    string    query    要查询的桶名
  --location
    required    string    query    查询bucket所在的region
  --type
    required    string    query    查询类似，取值“folders”“objects”前者为查询目录，后者为查询对象
  --prefix
    optional    string    query    对象名前缀，可以理解为文件夹路径
```

## 请求示例

1. 执行 `hcloud CloudRTC ListObsBucketObjects/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudRTC ListObsBucketObjects/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "bucket": "value",
    "location": "value",
    "prefix": "value",
    "type": "value"
  }
}
```

```bash
hcloud CloudRTC ListObsBucketObjects/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    对象的总数
  objects.[N].file_name
    string    对象名
  objects.[N].size
    integer    文件大小，单位KB
  objects.[N].last_modified
    string    上次修改时间，格式如：2020/07/16 15:11:55 GMT+08:00
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
