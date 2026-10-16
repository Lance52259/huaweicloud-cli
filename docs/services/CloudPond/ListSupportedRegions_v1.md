# ListSupportedRegions

查询支持CloudPond接入的华为云区域（region）列表。

- 云服务：CloudPond（CloudPond）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/regions`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    选择接口返回信息的语言类型，默认为中文"zh-cn"
  --domain_id
    required    string    path    path中租户的账号ID
  --limit
    optional    integer    query    每页的数量
  --marker
    optional    string    query    分页标识
  --sort_dir.[N]
    optional    array<string>    query    排序方向，取值范围：
    - desc：降序
    - acs：升序
  --sort_key.[N]
    optional    array<string>    query    排序字段
```

## 请求示例

1. 执行 `hcloud CloudPond ListSupportedRegions/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudPond ListSupportedRegions/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "sort_dir.[N]": [
      "value1"
    ],
    "sort_key.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud CloudPond ListSupportedRegions/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 4
  },
  "regions": [
    {
      "display_name": "华东-上海一",
      "region_id": "cn-east-3"
    },
    {
      "display_name": "华北-北京四",
      "region_id": "cn-north-4"
    },
    {
      "display_name": "华北-乌兰察布一",
      "region_id": "cn-north-9"
    },
    {
      "display_name": "华南-广州",
      "region_id": "cn-south-1"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
