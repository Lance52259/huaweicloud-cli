# ListSecurityGroupsByTags

使用标签过滤实例

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`POST /v2.0/{{project_id}}/security-groups/resource_instances/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action
    required    string    body    功能说明：操作标识
    取值范围：filter(过滤)，count(查询总条数)
  --limit
    optional    integer    body    功能说明：查询记录数
    取值范围：1-1000
    约束：action为count时此参数不生效；action为filter时默认为1000
  --matches.[N].key
    optional    string    body    键。当前仅限定为resource_name
  --matches.[N].value
    optional    string    body    值。每个值最大长度255个unicode字符，不能包含$ - . /等特殊字符。
  --offset
    optional    integer    body    功能说明：索引位置， 从offset指定的下一条数据开始查询。 查询第一页数据时，不需要传入此参数，查询后续页码数据时，将查询前一页数据时响应体中的值带入此参数
    约束：action为count时无此参数；action为filter时默认为0；必须为数字，不能为负数
  --tags.[N].key
    optional    string    body    功能说明：标签键
    约束：key不能为空
  --tags.[N].values.[N]
    optional    array<string>    body    功能描述：标签值列表。
    如果values为空列表，则表示any_value。value之间为或的关系。
```

## 请求示例

1. 执行 `hcloud VPC ListSecurityGroupsByTags/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC ListSecurityGroupsByTags/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "limit": 1,
    "matches": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "offset": 1,
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VPC ListSecurityGroupsByTags/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].resource_detail
    object    资源详情。 资源对象，用于扩展。默认为空
  resources.[N].resource_id
    string    资源ID
  resources.[N].resource_name
    string    资源名称，没有默认为空字符串
  resources.[N].tags.[N].key
    string    功能说明：标签键
    约束：同一资源的key值不能重复。
  resources.[N].tags.[N].value
    string    功能说明：标签值
  total_count
    integer    资源数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "resource_id": "cdfs_cefs_wesas_12_dsad",
      "resource_name": "resouece1",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        },
        {
          "key": "key2",
          "value": "value1"
        }
      ]
    }
  ],
  "total_count": 1000
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
