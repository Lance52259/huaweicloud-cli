# ListSupportedZones

查询支持CloudPond接入的华为云地区列表。
- 该接口支持企业项目细粒度权限的校验，具体细粒度请参见 ies:zone:list

- 云服务：CloudPond（CloudPond）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/zones`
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

1. 执行 `hcloud CloudPond ListSupportedZones/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudPond ListSupportedZones/v1 --skeleton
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
hcloud CloudPond ListSupportedZones/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  page_info
    string    -
  page_info.current_count
    integer    当前页数量。
  page_info.next_marker
    string    下一页标识。
  zones
    array    地区列表
  zones.code
    string    地区编码，如CN。不区分大小写，统一转为大写处理
  zones.name
    string    地区名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 0,
    "next_marker": "string"
  },
  "zones": [
    {
      "code": "string",
      "name": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
