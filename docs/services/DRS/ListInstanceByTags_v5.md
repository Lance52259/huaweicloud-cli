# ListInstanceByTags

查询资源实例列表。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/{{resource_type}}/resource-instances/filter`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --resource_type
    required    string    path    资源类型。
    - migration：实时迁移
    - sync：实时同步
    - cloudDataGuard：实时灾备
    - subscription：数据订阅
    - backupMigration：备份迁移
    - replay：录制回放
  --limit
    optional    integer    query    查询记录数，默认为1000，limit最多为1000,不能为负数，最小值为1。
  --offset
    optional    integer    query    索引位置，偏移量从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询）,必须为数字，不能为负数。
  --matches.[N].key
    optional    string    body    键，例如键值对{“aaa”:"bbb"}的key为"aaa"
  --matches.[N].value
    optional    string    body    值，例如键值对{“aaa”:"bbb"}的value为"bbb"
  --tags.[N].key
    optional    string    body    标签键。例如键值对{“aaa”:"bbb"}的key为"aaa"
  --tags.[N].values.[N]
    optional    array<string>    body    标签值。例如键值对{“aaa”:["bbb"]}的values为["bbb"]
  --without_any_tag
    optional    boolean    body    不包含任意一个标签，该字段为true时查询所有不带标签的资源，此时忽略 “tags”字段。该字段为false或者未提供该参数时，该条件不生效，即返回所有资源或按"tags"，"matches"等条件过滤。
```

## 请求示例

1. 执行 `hcloud DRS ListInstanceByTags/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ListInstanceByTags/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "matches": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": true
  },
  "path": {
    "project_id": "value",
    "resource_type": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DRS ListInstanceByTags/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总数。
  resources.[N].resource_id
    string    资源ID。
  resources.[N].resource_detail
    string    资源详情。 资源对象，用于扩展。默认为空。
  resources.[N].resource_name
    string    资源名称。
  resources.[N].tags.[N].key
    string    标签键。例如键值对{“aaa”:"bbb"}的key为"aaa"
  resources.[N].tags.[N].value
    string    标签值。例如键值对{“aaa”:"bbb"}的value为"bbb"
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "resource_detail": "",
      "resource_id": "2f4af282-d13e-4b10-a1eb-609b47fjb201",
      "resource_name": "DRS-5634",
      "tags": [
        {
          "key": "aaaaa",
          "value": "bbbbb"
        },
        {
          "key": "zzzz",
          "value": ""
        }
      ]
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
